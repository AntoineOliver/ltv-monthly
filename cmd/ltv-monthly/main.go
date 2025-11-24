package main

import (
	"flag"
	"log"
	"os"

	"ltv-monthly/internal/db"
	"ltv-monthly/internal/runner"
)

// -----------------------------------------------------------------------------
// Programme principal – documentation "lite"
// -----------------------------------------------------------------------------
// Ce programme calcule la LTV mensuelle par cohorte à partir d'une base SQL.
// Étapes globales :
//   1. Lecture des arguments CLI (--dsn, --start_month, --end_month, --debug)
//   2. Connexion à la base de données
//   3. Orchestration complète via runner.Run()
//   4. Affichage stdout des LTV par cohorte
//
// Le mode debug (--debug) active un logging plus verbeux.
// -----------------------------------------------------------------------------

func main() {

	// --- Configuration du logger (horodatage + niveau simulé) ---
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	// --- Arguments CLI ---
	dsn := flag.String("dsn", "", "Data Source Name (ex: user:pwd@tcp(host:port)/dbname)")
	startMonth := flag.String("start_month", "", "Mois de début des cohortes (MMYYYY)")
	endMonth := flag.String("end_month", "", "Mois de fin des cohortes (MMYYYY)")
	debug := flag.Bool("debug", false, "Mode debug (verbose)")

	flag.Parse()

	// --- Validation minimale des arguments ---
	if *dsn == "" || *startMonth == "" || *endMonth == "" {
		log.Println("ERROR: arguments manquants.")
		log.Fatal("Usage: --dsn <dsn> --start_month MMYYYY --end_month MMYYYY [--debug]")
	}

	// --- Log de début ---
	log.Println("INFO: Initialisation du calcul LTV mensuel")

	// --- Connexion DB ---
	log.Println("INFO: Connexion à la base...")
	conn, err := db.Connect(*dsn)
	if err != nil {
		log.Fatalf("ERROR: échec connexion DB : %v", err)
	}
	defer func() {
		log.Println("INFO: Fermeture connexion DB")
		_ = conn.Close()
	}()

	// --- Orchestration principale ---
	if err := runner.Run(conn, *startMonth, *endMonth, *debug); err != nil {
		log.Fatalf("ERROR: échec Run() : %v", err)
	}

	log.Println("INFO: Traitement terminé avec succès.")
}
