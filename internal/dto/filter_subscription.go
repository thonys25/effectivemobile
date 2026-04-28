package dto

import "time"

type FilterSubscriptionDTO struct {
	ServiceName string
	UserId      string
	From        time.Time
	To          time.Time
}
