// tools/compare/main.go
package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"ltv-monthly/tools/compare"
)

func main() {
	// DSN pour B1 et B2
	dsnB1 := "amine:TestQuantic3009&@tcp(51.159.207.196:29850)/amine_test01"
	dsnB2 := "amine:TestQuantic3009&@tcp(51.159.207.196:29850)/amine_test02"

	// Connexions
	connB1, err := sql.Open("mysql", dsnB1)
	if err != nil {
		log.Fatal(err)
	}
	defer connB1.Close()

	connB2, err := sql.Open("mysql", dsnB2)
	if err != nil {
		log.Fatal(err)
	}
	defer connB2.Close()

	// Période d’analyse
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)

	// Récupération des événements
	eventsB1, err := compare.GetEventsBetween(connB1, from, to)
	if err != nil {
		log.Fatal(err)
	}

	eventsB2, err := compare.GetEventsBetween(connB2, from, to)
	if err != nil {
		log.Fatal(err)
	}

	// Comparaison
	missing := compare.CompareEvents(eventsB1, eventsB2)

	// Rapport
	compare.PrintSnapshotDiff(len(eventsB1), len(eventsB2), len(missing))
	compare.ReportMissingEvents(missing)
}
