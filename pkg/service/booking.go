package service

import (
	"Prog"
	"Prog/pkg/repository"
	"database/sql"
	"errors"
	"fmt"
)

type BookingService struct {
	repo repository.Booking
}

func NewBookingService(repo repository.Booking) *BookingService {
	return &BookingService{repo: repo}
}

func (s *BookingService) CreateBooking(userId int, input Prog.CreateBookingInput) (int, error) {
	if input.Start.After(input.End) || input.Start.Equal(input.End) {
		return 0, errors.New("Invalid time range")
	}

	conflict, err := s.repo.HasBookingConflict(input.ResourceId, input.Start, input.End)
	if err != nil {
		return 0, err
	}
	if conflict {
		return 0, fmt.Errorf("resource %d is already booked at this time", input.ResourceId)
	}

	booking := Prog.Booking{
		Resource_id: input.ResourceId,
		User_id:     userId,
		Start:       input.Start,
		End:         input.End,
	}
	return s.repo.CreateBooking(booking)
}

func (s *BookingService) GetAllBookings() ([]Prog.Booking, error) {
	return s.repo.GetAllBookings()
}

func (s *BookingService) GetBookingById(id int) (Prog.Booking, error) {
	return s.repo.GetBookingById(id)
}

func (s *BookingService) UpdateBooking(id int, input Prog.UpdateBookingInput) error {
	return s.repo.UpdateBooking(id, input)
}

func (s *BookingService) DeleteBookingById(id int) error {
	_, err := s.repo.GetBookingById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("booking with id %d not found", id)
		}
		return err
	}
	return s.repo.DeleteBookingById(id)
}
