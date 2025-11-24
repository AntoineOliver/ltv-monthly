package ltv

import (
	"log"
	"os"
	"ltv-monthly/internal/models"
	"ltv-monthly/internal/utils"
	"time"
)

// -----------------------------------------------------------------------------
// BuildCohortsFromFirstOrders — documentation "lite"
// -----------------------------------------------------------------------------
// Construit les cohortes mensuelles entre startMonth et endMonth (inclus).
// firstOrders : map[customerID] => date de première commande.
//
// Règles :
//  - Aucun changement de logique métier
//  - Logs horodatés (INFO, WARNING, ERROR)
//  - Pas de dépendances externes
// -----------------------------------------------------------------------------
func BuildCohortsFromFirstOrders(firstOrders map[int64]time.Time, startMonth, endMonth string) (map[string]*models.Cohort, error) {

	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("INFO: Construction des cohortes :", startMonth, "→", endMonth)

	startT, err := utils.ParseMonth(startMonth)
	if err != nil {
		log.Println("ERROR: ParseMonth(startMonth) :", err)
		return nil, err
	}
	endT, err := utils.ParseMonth(endMonth)
	if err != nil {
		log.Println("ERROR: ParseMonth(endMonth) :", err)
		return nil, err
	}

	months := utils.MonthRange(startT, endT)
	log.Printf("INFO: %d mois détectés pour les cohortes.\n", len(months))

	cohorts := make(map[string]*models.Cohort, len(months))
	for _, m := range months {
		k := utils.MonthKey(m)
		cohorts[k] = &models.Cohort{
			MonthKey:  k,
			Customers: []int64{},
		}
	}

	// assign customers
	for cid, fo := range firstOrders {
		monthKey := utils.MonthKey(fo)
		if cohort, ok := cohorts[monthKey]; ok {
			cohort.Customers = append(cohort.Customers, cid)
		}
	}

	log.Println("INFO: Cohortes construites avec succès.")
	return cohorts, nil
}
