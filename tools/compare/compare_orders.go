package compare

import (
	"database/sql"
)

func GetCustomerFirstOrders(conn *sql.DB) (map[int64]string, error) {
	query := `
        SELECT CustomerID, MIN(EventDate) AS first_order
        FROM CustomerEventData
        WHERE EventTypeID = 6
        GROUP BY CustomerID
    `
	rows, err := conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64]string)
	for rows.Next() {
		var customerID sql.NullInt64
		var firstOrder sql.NullString
		if err := rows.Scan(&customerID, &firstOrder); err != nil {
			return nil, err
		}
		if customerID.Valid && firstOrder.Valid {
			result[customerID.Int64] = firstOrder.String
		}
	}
	return result, nil
}
