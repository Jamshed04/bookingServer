package Prog

import (
	"errors"
	"time"
)

type Booking struct {
	Booking_id  int       `db:"booking_id" json:"booking_id"`
	Resource_id int       `db:"resource_id" json:"resource_id"`
	User_id     int       `db:"user_id" json:"user_id"`
	Start       time.Time `db:"start_time" json:"start_time"`
	End         time.Time `db:"end_time" json:"end_time"`
}

type Resource struct {
	Resource_id int    `db:"resource_id" json:"resource_id"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	Count       int    `db:"count" json:"count"`
}

type UpdateResourceInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Count       *int    `json:"count"`
}

type UpdateBookingInput struct {
	Resource_id *int       `json:"resource_id"`
	Start       *time.Time `json:"start_time"`
	End         *time.Time `json:"end_time"`
}

func (i UpdateResourceInput) Validate() error {
	if i.Name == nil && i.Description == nil && i.Count == nil {
		return errors.New("update structure has no values")
	}

	return nil
}

type CreateBookingInput struct {
	ResourceId int       `json:"resource_id"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
}
