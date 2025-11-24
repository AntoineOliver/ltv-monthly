package models

// Cohort represents a monthly cohort
type Cohort struct {
	MonthKey  string  // "MM/YYYY" like "01/2025"
	Customers []int64 // list of customer IDs in this cohort
}
