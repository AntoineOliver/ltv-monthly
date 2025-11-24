package runner

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"sort"
	"time"

	"ltv-monthly/internal/db"
	"ltv-monthly/internal/ltv"
	"ltv-monthly/internal/models"
	"ltv-monthly/internal/utils"
)

// logInfo ajoute horodatage et classification INFO
func logInfo(format string, args ...interface{}) {
	log.Printf("[%s] INFO: %s", time.Now().UTC().Format(time.RFC3339), fmt.Sprintf(format, args...))
}

// Run orchestrates load, compute, export
func Run(conn *sql.DB, startMonth, endMonth string, debug bool) error {
	logInfo("Début du traitement LTV")

	// --- Étape 0 : gestion DSN sécurisé ---
	dsnEnv := os.Getenv("LTV_DSN")
	if dsnEnv != "" && conn == nil {
		var err error
		conn, err = db.Connect(dsnEnv)
		if err != nil {
			return fmt.Errorf("connexion DB via variable d'environnement LTV_DSN: %v", err)
		}
		defer conn.Close()
		logInfo("Connexion DB établie via variable d'environnement")
	}

	// 1) compute observation date = first day of current month at 00:00 UTC
	now := time.Now().UTC()
	observationDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	windowEnd := observationDate // exclusive
	if debug {
		logInfo("Observation date (exclusive): %s", observationDate.Format(time.RFC3339))
	}

	// 2) Load first orders per customer
	firstOrders, err := db.GetFirstOrders(conn)
	if err != nil {
		return fmt.Errorf("GetFirstOrders: %v", err)
	}
	logInfo("Nombre de clients avec première commande: %d", len(firstOrders))

	// 3) Build cohorts
	cohorts, err := ltv.BuildCohortsFromFirstOrders(firstOrders, startMonth, endMonth)
	if err != nil {
		return fmt.Errorf("BuildCohorts: %v", err)
	}
	logInfo("Cohortes construites: %d", len(cohorts))

	// 4) Load events
	startT, _ := utils.ParseMonth(startMonth)
	events, err := db.GetEventsBetween(conn, startT, windowEnd)
	if err != nil {
		return fmt.Errorf("GetEventsBetween: %v", err)
	}
	logInfo("Événements chargés: %d", len(events))

	// 5) Filter events for cohort customers & collect contentIDs
	contentSet := make(map[int64]struct{})
	customerInRange := make(map[int64]bool)
	for _, cohort := range cohorts {
		for _, cid := range cohort.Customers {
			customerInRange[cid] = true
		}
	}

	filteredEvents := make([]db.EventRow, 0, len(events))
	for i, e := range events {
		if !customerInRange[e.CustomerID] {
			continue
		}
		filteredEvents = append(filteredEvents, e)
		if e.ContentID != 0 {
			contentSet[e.ContentID] = struct{}{}
		}
		// barre de progression simple
		if i%1000 == 0 && debug {
			logInfo("Progression filtrage événements: %d/%d", i+1, len(events))
		}
	}
	logInfo("Événements après filtrage: %d", len(filteredEvents))

	// 6) Build slice of contentIDs
	var contentIDs []int64
	for id := range contentSet {
		contentIDs = append(contentIDs, id)
	}

	// 7) Load PriceHisto
	priceHistoMap, err := db.GetContentPrices(conn, contentIDs)
	if err != nil {
		return fmt.Errorf("GetContentPrices: %v", err)
	}
	logInfo("Prix chargés pour %d contenus", len(priceHistoMap))

	// 8) Build price map
	priceMap := ltv.BuildPriceMap(priceHistoMap)

	// 9) Compute revenue per customer
	revenueMap := ltv.ComputeRevenueMap(filteredEvents, priceMap)

	// 10) Compute LTV per cohort
	ltvByCohort := ltv.CalculateLTVFromData(convertCohortsToModels(cohorts), nil, priceMap, revenueMap)

	// 11) Print results in chronological order
	ordered := make([]string, 0, len(ltvByCohort))
	for k := range ltvByCohort {
		ordered = append(ordered, k)
	}
	sort.Slice(ordered, func(i, j int) bool {
		ti, _ := utils.ParseMonth(stringsToMMYYYY(ordered[i]))
		tj, _ := utils.ParseMonth(stringsToMMYYYY(ordered[j]))
		return ti.Before(tj)
	})

	fmt.Println("month_year ; ltv_avg_gross_on_period")
	for _, k := range ordered {
		fmt.Printf("%s ; %.18f\n", k, ltvByCohort[k])
	}

	logInfo("Traitement LTV terminé")
	return nil
}

// convertCohortsToModels: no-op pour séparation
func convertCohortsToModels(cohorts map[string]*models.Cohort) map[string]*models.Cohort {
	return cohorts
}

// stringsToMMYYYY: convert "MM/YYYY" -> "MMYYYY"
func stringsToMMYYYY(monthKey string) string {
	return monthKey[0:2] + monthKey[3:7]
}
