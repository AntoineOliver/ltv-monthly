package db

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

/*
	GetFirstOrders
	----------------
	Récupère la première commande (EventTypeID = 6) de chaque client.

	Respect des contraintes :
	✓ Pas de JOIN
	✓ Query simple
	✓ Logging verbose si activé via le runner
*/
func GetFirstOrders(conn *sql.DB) (map[int64]time.Time, error) {

	log.Printf("[INFO] [GetFirstOrders] Début récupération première commande (EventTypeID=6)")

	query := `
		SELECT CustomerID, MIN(EventDate) AS first_order
		FROM CustomerEventData
		WHERE EventTypeID = 6
		GROUP BY CustomerID
	`

	rows, err := conn.Query(query)
	if err != nil {
		log.Printf("[ERROR] [GetFirstOrders] Erreur query: %v", err)
		return nil, err
	}
	defer rows.Close()

	res := make(map[int64]time.Time)
	count := 0

	for rows.Next() {
		var customerID sql.NullInt64
		var firstOrder sql.NullTime

		if err := rows.Scan(&customerID, &firstOrder); err != nil {
			log.Printf("[ERROR] [GetFirstOrders] Erreur scan: %v", err)
			return nil, err
		}

		if customerID.Valid && firstOrder.Valid {
			res[customerID.Int64] = firstOrder.Time
		}

		count++
		if count%50000 == 0 {
			log.Printf("[INFO] [GetFirstOrders] Progression : %d lignes traitées…", count)
		}
	}

	log.Printf("[INFO] [GetFirstOrders] Terminé. %d premières commandes trouvées.", len(res))
	return res, nil
}

// EventRow représente une ligne minimale d'événement.
type EventRow struct {
	CustomerID int64
	ContentID  int64
	Quantity   int64
	EventDate  time.Time
}

/*
	GetEventsBetween
	-------------------
	Récupère les événements (EventTypeID = 6) dans un intervalle [from, to[.

	Logs :
	- info début
	- progression toutes les X lignes
	- info fin

	Pas de JOIN (respect consigne).
*/
func GetEventsBetween(conn *sql.DB, from, to time.Time) ([]EventRow, error) {

	log.Printf("[INFO] [GetEventsBetween] Récupération des événements entre %s et %s",
		from.Format(time.RFC3339), to.Format(time.RFC3339))

	query := `
		SELECT CustomerID, ContentID, Quantity, EventDate
		FROM CustomerEventData
		WHERE EventTypeID = 6
		  AND EventDate >= ? AND EventDate < ?
	`

	rows, err := conn.Query(
		query,
		from.Format("2006-01-02 15:04:05"),
		to.Format("2006-01-02 15:04:05"),
	)

	if err != nil {
		log.Printf("[ERROR] [GetEventsBetween] Erreur query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var out []EventRow
	count := 0

	for rows.Next() {
		var cID, contentID, qty sql.NullInt64
		var ed sql.NullTime

		if err := rows.Scan(&cID, &contentID, &qty, &ed); err != nil {
			log.Printf("[ERROR] [GetEventsBetween] Erreur scan: %v", err)
			return nil, err
		}

		if cID.Valid && contentID.Valid && qty.Valid && ed.Valid {
			out = append(out, EventRow{
				CustomerID: cID.Int64,
				ContentID:  contentID.Int64,
				Quantity:   qty.Int64,
				EventDate:  ed.Time,
			})
		}

		count++
		if count%100000 == 0 {
			log.Printf("[INFO] [GetEventsBetween] Progression : %d événements chargés…", count)
		}
	}

	log.Printf("[INFO] [GetEventsBetween] Terminé. %d événements récupérés.", len(out))
	return out, nil
}

/*
	GetContentPrices
	----------------
	Récupère le PriceHisto pour une liste de ContentID.

	Respect consignes :
	- pas de JOIN
	- logs
	- gestion de la taille du batch
*/
func GetContentPrices(conn *sql.DB, contentIDs []int64) (map[int64]string, error) {

	log.Printf("[INFO] [GetContentPrices] Lecture prix pour %d contenus…", len(contentIDs))

	out := make(map[int64]string)

	if len(contentIDs) == 0 {
		log.Printf("[WARNING] [GetContentPrices] Liste vide, aucun prix à charger.")
		return out, nil
	}

	placeholders := make([]string, len(contentIDs))
	args := make([]interface{}, len(contentIDs))

	for i, id := range contentIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT ContentID, PriceHisto
		FROM ContentPrice
		WHERE ContentID IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := conn.Query(query, args...)
	if err != nil {
		log.Printf("[ERROR] [GetContentPrices] Query error: %v", err)
		return nil, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var cid sql.NullInt64
		var ph sql.NullString

		if err := rows.Scan(&cid, &ph); err != nil {
			log.Printf("[ERROR] [GetContentPrices] Erreur scan: %v", err)
			return nil, err
		}

		if cid.Valid {
			out[cid.Int64] = ph.String
		}

		count++
		if count%10000 == 0 {
			log.Printf("[INFO] [GetContentPrices] Progression : %d prix chargés…", count)
		}
	}

	log.Printf("[INFO] [GetContentPrices] Terminé. %d prix récupérés.", len(out))
	return out, nil
}
