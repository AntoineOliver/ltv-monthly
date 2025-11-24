package db

import (
	"database/sql"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

// -----------------------------------------------------------------------------
// Connect – documentation "lite"
// -----------------------------------------------------------------------------
// Établit une connexion SQL à partir d'un DSN fourni.
//
// Particularités :
//   - Ajoute automatiquement le paramètre parseTime=true si absent
//   - Loggue les étapes principales (INFO / WARNING / ERROR)
//   - Aucun changement de la logique métier existante
//
// La connexion retournée n'est pas testée avec Ping(), cela reste à la charge
// de l'appelant si nécessaire.
// -----------------------------------------------------------------------------

func Connect(dsn string) (*sql.DB, error) {

	// Logger configuré pour respecter les consignes générales
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	log.Println("INFO: Préparation de la connexion DB")

	// Ajout automatique du paramètre parseTime=true
	if !strings.Contains(dsn, "parseTime=") {
		log.Println("WARNING: Paramètre parseTime manquant, ajout automatique.")
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn = dsn + sep + "parseTime=true"
	}

	log.Println("INFO: Ouverture de la connexion SQL driver=mysql")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Printf("ERROR: Impossible d'ouvrir la connexion SQL : %v\n", err)
		return nil, err
	}

	log.Println("INFO: Connexion SQL initialisée (sql.Open OK)")
	return db, nil
}
