package request

import (
	"goeffective/internal/utils"
	"time"
)

type FilterSubscriptionRequest struct {
	UserId      string `json:"user_id"`
	ServiceName string `json:"service_name"`
	From        string `json:"from"`
	To          string `json:"to"`
}

func (s *FilterSubscriptionRequest) GetFromValue() time.Time {
	value, err := utils.ParseMonthYear(s.From)
	if err != nil {
		return time.Time{}
	}
	return value
}

func (s *FilterSubscriptionRequest) GetToValue() time.Time {
	value, err := utils.ParseMonthYear(s.To)
	if err != nil {
		return time.Time{}
	}
	return value.AddDate(0, 1, -1)
}
