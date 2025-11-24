package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"ltv-monthly/tools/compare"
)

func main() {

	// --- Config ---
	b1dsn := "amine:TestQuantic3009&@tcp(51.159.207.196:29850)/amine_test01"
	b2dsn := "amine:TestQuantic3009&@tcp(51.159.207.196:29850)/amine_test02"


	if b1dsn == "" || b2dsn == "" {
		log.Fatal("Veuillez définir B1_DSN et B2_DSN")
	}

	// --- Connexion ---
	b1, err := sql.Open("mysql", b1dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer b1.Close()

	b2, err := sql.Open("mysql", b2dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer b2.Close()

	// --- Plage temporelle ---
	from := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)

	// --- Extraction ---
	eventsB1, err := compare.GetEventsBetween(b1, from, to)
	if err != nil {
		log.Fatal(err)
	}
	eventsB2, err := compare.GetEventsBetween(b2, from, to)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("B1 rows: %d", len(eventsB1))
	log.Printf("B2 rows: %d", len(eventsB2))

	// --- Diff ---
	missing := compare.FindMissing(eventsB1, eventsB2)

	log.Printf("Rows missing in B2: %d", len(missing))

	// --- Génération fichiers ---
	writeSQL(missing)
	writeCSV(missing)

	// diagnostic JSON
	writeDiagnosticsJSON(missing, b2)

	log.Printf("Fichiers générés : missing_events.sql, missing_events.csv, missing_events_review.json")
	log.Println("Aucune modification n’a été faite en base.")
}


func writeSQL(missing []compare.EventRow) {
	f, _ := os.Create("missing_events.sql")
	defer f.Close()

	for _, e := range missing {
		line := fmt.Sprintf(
			"INSERT INTO CustomerEventData(CustomerID, ContentID, Quantity, EventDate, EventTypeID) VALUES (%d, %d, %d, '%s', 6);\n",
			e.CustomerID, e.ContentID, e.Quantity, e.EventDate.Format("2006-01-02 15:04:05"),
		)
		f.WriteString(line)
	}
}

func writeCSV(missing []compare.EventRow) {
	f, _ := os.Create("missing_events.csv")
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	w.Write([]string{"CustomerID", "ContentID", "Quantity", "EventDate"})
	for _, e := range missing {
		w.Write([]string{
			fmt.Sprint(e.CustomerID),
			fmt.Sprint(e.ContentID),
			fmt.Sprint(e.Quantity),
			e.EventDate.Format("2006-01-02 15:04:05"),
		})
	}
}

func writeDiagnosticsJSON(missing []compare.EventRow, b2 *sql.DB) {
	out := []compare.DiagnoseResult{}

	for _, e := range missing {
		r, err := compare.DiagnoseDifference(e, b2)
		if err == nil {
			out = append(out, *r)
		}
	}

	f, _ := os.Create("missing_events_review.json")
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}
