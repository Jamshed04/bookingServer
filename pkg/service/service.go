package service

import (
	"Prog"
	"Prog/pkg/repository"
)

type Authorization interface {
	CreateUser(user Prog.User) (int, error)
	GenerateToken(email, password string) (string, error)
	ParseToken(token string) (int, string, error)
}
type Booking interface {
	CreateBooking(userId int, input Prog.CreateBookingInput) (int, error)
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

type Service struct {
	Authorization
	Booking
	Resource
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
		Resource:      NewResourceService(repos.Resource),
		Booking:       NewBookingService(repos.Booking),
	}
}
