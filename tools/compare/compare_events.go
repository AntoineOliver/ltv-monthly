package compare

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// EventRow représente un événement minimal
type EventRow struct {
	CustomerID int64
	ContentID  int64
	Quantity   int64
	EventDate  time.Time
	OrderID    sql.NullInt64
}

// GetEventsBetween récupère tous les événements de type "commande" (EventTypeID=6)
// entre from (inclusif) et to (exclusif)
func GetEventsBetween(conn *sql.DB, from, to time.Time) ([]EventRow, error) {
	query := `
		SELECT CustomerID, ContentID, Quantity, EventDate
		FROM CustomerEventData
		WHERE EventTypeID = 6
		  AND EventDate >= ? AND EventDate < ?
	`
	rows, err := conn.Query(query, from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []EventRow
	for rows.Next() {
		var cID sql.NullInt64
		var contentID sql.NullInt64
		var qty sql.NullInt64
		var edRaw []byte

		if err := rows.Scan(&cID, &contentID, &qty, &edRaw); err != nil {
			return nil, fmt.Errorf("scan event row: %w", err)
		}

		if cID.Valid && contentID.Valid && qty.Valid && edRaw != nil {
			ed, err := time.Parse("2006-01-02 15:04:05", string(edRaw))
			if err != nil {
				return nil, fmt.Errorf("parse EventDate '%s': %w", string(edRaw), err)
			}

			events = append(events, EventRow{
				CustomerID: cID.Int64,
				ContentID:  contentID.Int64,
				Quantity:   qty.Int64,
				EventDate:  ed,
			})
		}
	}

	return events, nil
}

// CountEvents retourne le nombre d'événements
func CountEvents(events []EventRow) int {
	return len(events)
}

// MaxEventDate retourne la date maximale dans les événements
func MaxEventDate(events []EventRow) *time.Time {
	if len(events) == 0 {
		return nil
	}
	max := events[0].EventDate
	for _, e := range events[1:] {
		if e.EventDate.After(max) {
			max = e.EventDate
		}
	}
	return &max
}

// EventIDs retourne les tuples CustomerID + ContentID
func EventIDs(events []EventRow) [][2]int64 {
	out := make([][2]int64, len(events))
	for i, e := range events {
		out[i] = [2]int64{e.CustomerID, e.ContentID}
	}
	return out
}

// CompareEvents retourne les événements présents dans events1 mais absents de events2
func CompareEvents(events1, events2 []EventRow) []EventRow {
	set := make(map[[2]int64]bool)
	for _, e := range events2 {
		set[[2]int64{e.CustomerID, e.ContentID}] = true
	}
	var missing []EventRow
	for _, e := range events1 {
		if !set[[2]int64{e.CustomerID, e.ContentID}] {
			missing = append(missing, e)
		}
	}
	return missing
}
