package compare

import (
	"database/sql"
	"fmt"
	"time"
)

// DiagnoseResult représente l'analyse approfondie d'une divergence
type DiagnoseResult struct {
	Status      string     `json:"status"` // "missing_in_B2", "different", "exists_with_changes"
	Reason      string     `json:"reason"`
	Existing    *EventRow  `json:"existing,omitempty"`
	Expected    EventRow   `json:"expected"`
}

// DiagnoseDifference analyse pourquoi un événement manque dans B2
func DiagnoseDifference(expected EventRow, connB2 *sql.DB) (*DiagnoseResult, error) {

	query := `
		SELECT CustomerID, ContentID, Quantity, EventDate
		FROM CustomerEventData
		WHERE EventTypeID = 6
		  AND CustomerID = ?
		  AND ContentID = ?
		  AND ABS(TIMESTAMPDIFF(SECOND, EventDate, ?)) < 2
	`

	row := connB2.QueryRow(
		query,
		expected.CustomerID,
		expected.ContentID,
		expected.EventDate.Format("2006-01-02 15:04:05"),
	)

	var cID sql.NullInt64
	var contentID sql.NullInt64
	var qty sql.NullInt64
	var eventDateRaw []byte

	err := row.Scan(&cID, &contentID, &qty, &eventDateRaw)
	if err == sql.ErrNoRows {
		return &DiagnoseResult{
			Status:  "missing_in_B2",
			Reason:  "event does not exist in B2",
			Expected: expected,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("diagnose scan: %w", err)
	}

	parsedDate, _ := time.Parse("2006-01-02 15:04:05", string(eventDateRaw))

	existing := EventRow{
		CustomerID: cID.Int64,
		ContentID:  contentID.Int64,
		Quantity:   qty.Int64,
		EventDate:  parsedDate,
	}

	// Comparaison détaillée
	if existing.Quantity != expected.Quantity ||
		!existing.EventDate.Equal(expected.EventDate) {

		return &DiagnoseResult{
			Status:   "different",
			Reason:   "event exists but differs in quantity or date",
			Expected: expected,
			Existing: &existing,
		}, nil
	}

	return &DiagnoseResult{
		Status:   "exists_with_changes",
		Reason:   "event matched but some fields differ slightly",
		Expected: expected,
		Existing: &existing,
	}, nil
}
