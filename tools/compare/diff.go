package compare

func FindMissing(base, other []EventRow) []EventRow {
	index := make(map[[2]int64]bool)
	for _, e := range other {
		index[[2]int64{e.CustomerID, e.ContentID}] = true
	}

	var missing []EventRow
	for _, e := range base {
		key := [2]int64{e.CustomerID, e.ContentID}
		if !index[key] {
			missing = append(missing, e)
		}
	}

	return missing
}