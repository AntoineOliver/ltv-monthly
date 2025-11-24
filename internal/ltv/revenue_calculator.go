package ltv

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"strings"

	"ltv-monthly/internal/db"
)

// -----------------------------------------------------------------------------
// parsePriceFromPriceHisto — documentation "lite"
// -----------------------------------------------------------------------------
// Extrait le prix actuel d'un champ PriceHisto dans différents formats.
// Aucun changement de logique : parsing JSON, tableau, chaîne avec ; ou :
// ----------------------------------------------------------------------------- 
func parsePriceFromPriceHisto(ph string) float64 {
	ph = strings.TrimSpace(ph)
	if ph == "" {
		return 0.0
	}

	// JSON array/object
	if strings.HasPrefix(ph, "{") || strings.HasPrefix(ph, "[") {
		var arr []map[string]interface{}
		if err := json.Unmarshal([]byte(ph), &arr); err == nil && len(arr) > 0 {
			var bestPrice float64
			var bestTs int64
			for _, obj := range arr {
				var p float64
				if v, ok := obj["price"]; ok {
					switch vv := v.(type) {
					case float64:
						p = vv
					case string:
						f, _ := strconv.ParseFloat(vv, 64)
						p = f
					}
				} else if v, ok := obj["Price"]; ok {
					switch vv := v.(type) {
					case float64:
						p = vv
					case string:
						f, _ := strconv.ParseFloat(vv, 64)
						p = f
					}
				}
				var ts int64
				if v, ok := obj["updatedAt"]; ok {
					switch vv := v.(type) {
					case float64:
						ts = int64(vv)
					case string:
						if i, err := strconv.ParseInt(vv, 10, 64); err == nil {
							ts = i
						}
					}
				}
				if ts > bestTs {
					bestTs = ts
					bestPrice = p
				} else if bestTs == 0 {
					bestPrice = p
				}
			}
			return bestPrice
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(ph), &obj); err == nil {
			if v, ok := obj["price"]; ok {
				switch vv := v.(type) {
				case float64:
					return vv
				case string:
					f, _ := strconv.ParseFloat(vv, 64)
					return f
				}
			}
			if v, ok := obj["Price"]; ok {
				switch vv := v.(type) {
				case float64:
					return vv
				case string:
					f, _ := strconv.ParseFloat(vv, 64)
					return f
				}
			}
		}
	}

	// ; or | separated
	if strings.Contains(ph, ";") {
		parts := strings.Split(ph, ";")
		last := strings.TrimSpace(parts[len(parts)-1])
		if last == "" {
			for i := len(parts) - 1; i >= 0; i-- {
				if strings.TrimSpace(parts[i]) != "" {
					last = strings.TrimSpace(parts[i])
					break
				}
			}
		}
		var valuePart string
		if strings.Contains(last, ":") {
			ps := strings.SplitN(last, ":", 2)
			valuePart = strings.TrimSpace(ps[1])
		} else if strings.Contains(last, "|") {
			ps := strings.SplitN(last, "|", 2)
			valuePart = strings.TrimSpace(ps[1])
		} else {
			valuePart = strings.TrimSpace(last)
		}
		if f, err := strconv.ParseFloat(valuePart, 64); err == nil {
			return f
		}
	}

	// fallback plain number
	if f, err := strconv.ParseFloat(ph, 64); err == nil {
		return f
	}

	return 0.0
}

// -----------------------------------------------------------------------------
// BuildPriceMap — version documentée + logs
// -----------------------------------------------------------------------------
func BuildPriceMap(priceHistoMap map[int64]string) map[int64]float64 {

	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("INFO: Construction de priceMap…")

	out := make(map[int64]float64, len(priceHistoMap))
	for cid, ph := range priceHistoMap {
		out[cid] = parsePriceFromPriceHisto(ph)
	}

	log.Printf("INFO: %d prix chargés.\n", len(out))
	return out
}

// -----------------------------------------------------------------------------
// ComputeRevenueMap — version améliorée
// -----------------------------------------------------------------------------
func ComputeRevenueMap(events []db.EventRow, priceMap map[int64]float64) map[int64]float64 {

	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	log.Printf("INFO: Calcul des revenus clients (%d événements)…\n", len(events))

	revenue := make(map[int64]float64)
	total := len(events)
	step := total / 20 // barre de progression simple

	for i, e := range events {
		price := 0.0
		if p, ok := priceMap[e.ContentID]; ok {
			price = p
		}
		revenue[e.CustomerID] += float64(e.Quantity) * price

		if step > 0 && i%step == 0 {
			log.Printf("INFO: Progression %d%%\n", (i*100)/total)
		}
	}

	log.Println("INFO: RevenueMap générée.")
	return revenue
}
