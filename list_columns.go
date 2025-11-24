package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
)

func main() {
	dsn := "amine:TestQuantic3009&@tcp(51.159.207.196:29850)/amine_test01"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tables := []string{
		"Customer",
		"CustomerEventData",
		"ContentPrice",
		// ajoute ici toutes les tables importantes pour ton LTV
	}

	file, err := os.Create("columns_list.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	for _, table := range tables {
		fmt.Fprintf(file, "=== %s ===\n", table)

		rows, err := db.Query(fmt.Sprintf("SHOW COLUMNS FROM %s", table))
		if err != nil {
			log.Println("Erreur table", table, ":", err)
			continue
		}

		for rows.Next() {
			var Field, Type, Null, Key, Default, Extra sql.NullString
			err := rows.Scan(&Field, &Type, &Null, &Key, &Default, &Extra)
			if err != nil {
				log.Println(err)
				continue
			}
			fmt.Fprintf(file, "%s | %s | %s | %s | %s | %s\n", Field.String, Type.String, Null.String, Key.String, Default.String, Extra.String)
		}
		rows.Close()
		fmt.Fprintln(file)
	}

	fmt.Println("Colonnes exportées dans columns_list.txt")
}
