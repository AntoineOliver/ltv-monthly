package models

import "time"

// Event used internally for computations
type Event struct {
	CustomerID int64
	ContentID  int64
	Quantity   int64
	EventDate  time.Time
}
