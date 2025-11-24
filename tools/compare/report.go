package compare

import "fmt"

func ReportMissingEvents(events []EventRow) {
	fmt.Println("=== Events missing in B2 ===")
	for _, e := range events {
		fmt.Printf("CustomerID: %d, ContentID: %d, Quantity: %d, EventDate: %s\n",
			e.CustomerID, e.ContentID, e.Quantity, e.EventDate.Format("2006-01-02 15:04:05"))
	}
}
