package request

import (
	"errors"
	"goeffective/internal/utils"
	"goeffective/internal/validator"
	"time"
)

type UpdateSubscriptionRequest struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	StartDate   string `json:"start_date"`
}

func (u *UpdateSubscriptionRequest) Validate() error {
	if u.ServiceName == "" || len(u.ServiceName) < 2 {
		return errors.New("service name must be at least 2 characters")
	}
	if u.Price <= 0 {
		return errors.New("price must be positive")
	}
	if !validator.ValidateDate(u.StartDate) {
		return errors.New("start_date must be MM-YYYY format")
	}
	return nil
}

func (u *UpdateSubscriptionRequest) GetDate() time.Time {
	value, err := utils.ParseMonthYear(u.StartDate)
	if err != nil {
		return time.Time{}
	}
	return value
}
