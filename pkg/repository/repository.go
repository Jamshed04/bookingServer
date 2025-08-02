package repository

import (
	"Prog"
	"github.com/jmoiron/sqlx"
	"time"
)

type Authorization interface {
	CreateUser(user Prog.User) (int, error)
	GetUser(email, password string) (Prog.User, error)
}
type Booking interface {
	CreateBooking(b Prog.Booking) (int, error)
	HasBookingConflict(resourceId int, start, end time.Time) (bool, error)
	GetAllBookings() ([]Prog.Booking, error)
	GetBookingById(id int) (Prog.Booking, error)
	UpdateBooking(id int, input Prog.UpdateBookingInput) error
	DeleteBookingById(id int) error
}

type Resource interface {
	CreateResource(resource Prog.Resource) (int, error)
	GetAllResources() ([]Prog.Resource, error)
	GetResourceById(id int) (Prog.Resource, error)
	DeleteResourceById(id int) error
	UpdateResource(id int, input Prog.UpdateResourceInput) error
}

type Repository struct {
	Authorization
	Booking
	Resource
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		Resource:      NewResourcePostgres(db),
		Booking:       NewBookingPostgres(db),
	}
}
