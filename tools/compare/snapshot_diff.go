package compare

import "fmt"

func PrintSnapshotDiff(b1Count, b2Count int, missing int) {
	fmt.Printf("B1 rows: %d\n", b1Count)
	fmt.Printf("B2 rows: %d\n", b2Count)
	fmt.Printf("Rows missing in B2: %d\n", missing)
}

