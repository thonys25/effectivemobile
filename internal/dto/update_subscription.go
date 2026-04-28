package dto

import "time"

type UpdateSubscriptionDTO struct {
	ID          int
	ServiceName string
	Price       int
	StartDate   time.Time
}
