package syncutils

import (
	"database/sql"
	"fmt"
)

func InsertMissingRows(connDest *sql.DB, table string, rows []map[string]interface{}) error {
	for _, row := range rows {
		columns := []string{}
		placeholders := []string{}
		values := []interface{}{}
		for k, v := range row {
			columns = append(columns, k)
			placeholders = append(placeholders, "?")
			values = append(values, v)
		}
		query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table,
			join(columns, ","), join(placeholders, ","))
		_, err := connDest.Exec(query, values...)
		if err != nil {
			return err
		}
	}
	return nil
}

func join(a []string, sep string) string {
	out := ""
	for i, s := range a {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
