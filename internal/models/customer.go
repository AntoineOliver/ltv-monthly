package models

import "time"

// Customer minimal struct used here
type Customer struct {
	ID             int64
	FirstOrderDate time.Time
}
