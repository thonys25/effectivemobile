package dto

import "time"

type CreateSubscriptionDTO struct {
	ServiceName string
	Price       int
	UserId      string
	StartDate   time.Time
}
