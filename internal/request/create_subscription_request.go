package request

import (
	"errors"
	"github.com/google/uuid"
	"goeffective/internal/utils"
	"goeffective/internal/validator"
	"time"
)

type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserId      string `json:"user_id"`
	StartDate   string `json:"start_date"`
}

func (c *CreateSubscriptionRequest) Validate() error {
	if c.ServiceName == "" || len(c.ServiceName) < 2 {
		return errors.New("service name cannot be short then 2 characters")
	}
	if c.Price <= 0 {
		return errors.New("price cannot be less than 1 RUB")
	}
	if _, err := uuid.Parse(c.UserId); err != nil {
		return errors.New("invalid user id")
	}
	if !validator.ValidateDate(c.StartDate) {
		return errors.New("Date must be formatted as MM-YYYY")
	}
	return nil
}

func (c *CreateSubscriptionRequest) GetDate() time.Time {
	value, err := utils.ParseMonthYear(c.StartDate)
	if err != nil {
		return time.Time{}
	}
	return value
}
