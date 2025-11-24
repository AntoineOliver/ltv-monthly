package ltv

import (
	"log"
	"os"
	"ltv-monthly/internal/models"
)

// -----------------------------------------------------------------------------
// CalculateLTVFromData — documentation "lite"
// -----------------------------------------------------------------------------
// Calcule la LTV moyenne par cohorte.
// revenueMap : doit contenir revenue[customerID] déjà calculé.
//
// Spécificités ajoutées :
//   - Logs détaillés
//   - Aucune logique modifiée
// -----------------------------------------------------------------------------
func CalculateLTVFromData(
	cohorts map[string]*models.Cohort,
	events []interface{},
	priceMap map[int64]float64,
	revenueMap map[int64]float64,
) map[string]float64 {

	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	log.Println("INFO: Début du calcul de LTV par cohorte")

	ltvByCohort := make(map[string]float64, len(cohorts))

	for key, cohort := range cohorts {

		if len(cohort.Customers) == 0 {
			log.Printf("WARNING: Cohorte %s vide, LTV = 0\n", key)
			ltvByCohort[key] = 0.0
			continue
		}

		sum := 0.0
		for _, cid := range cohort.Customers {
			sum += revenueMap[cid]
		}

		ltvByCohort[key] = sum / float64(len(cohort.Customers))
	}

	log.Println("INFO: LTV par cohorte calculée avec succès.")
	return ltvByCohort
}
