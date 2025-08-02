package repository

import (
	"Prog"
	"fmt"
	"github.com/jmoiron/sqlx"
	"strings"
	"time"
)

type BookingPostgres struct {
	db *sqlx.DB
}

func NewBookingPostgres(db *sqlx.DB) *BookingPostgres {
	return &BookingPostgres{db: db}
}

func (r *BookingPostgres) HasBookingConflict(resourceId int, start, end time.Time) (bool, error) {
	var exists bool
	query := `SELECT EXISTS (SELECT 1 FROM bookings WHERE resource_id = $1 AND (start_time < $3 and end_time > $2))`

	err := r.db.Get(&exists, query, resourceId, start, end)
	return exists, err
}

func (r *BookingPostgres) CreateBooking(b Prog.Booking) (int, error) {
	var id int
	query := `INSERT INTO bookings (resource_id, user_id, start_time, end_time) VALUES ($1, $2, $3, $4) RETURNING booking_id`

	err := r.db.Get(&id, query, b.Resource_id, b.User_id, b.Start, b.End)
	return id, err
}

func (r *BookingPostgres) GetAllBookings() ([]Prog.Booking, error) {
	var bookings []Prog.Booking
	query := fmt.Sprintf("SELECT booking_id, resource_id, user_id, start_time, end_time FROM %s", bookingsTable)

	err := r.db.Select(&bookings, query)
	return bookings, err
}

func (r *BookingPostgres) GetBookingById(id int) (Prog.Booking, error) {
	var booking Prog.Booking
	query := fmt.Sprintf("SELECT booking_id, resource_id, user_id, start_time, end_time FROM %s WHERE booking_id = $1", bookingsTable)

	err := r.db.Get(&booking, query, id)
	return booking, err
}

func (r *BookingPostgres) UpdateBooking(id int, input Prog.UpdateBookingInput) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	// Получаем текущее бронирование
	var current Prog.Booking
	err = tx.QueryRow(`SELECT resource_id, start_time, end_time FROM bookings WHERE booking_id=$1`, id).
		Scan(&current.Resource_id, &current.Start, &current.End)
	if err != nil {
		return err
	}

	// Обновляем значения, если в input что-то есть
	resourceID := current.Resource_id
	if input.Resource_id != nil {
		resourceID = *input.Resource_id
	}
	start := current.Start
	if input.Start != nil {
		start = *input.Start
	}
	end := current.End
	if input.End != nil {
		end = *input.End
	}

	// Валидация времени
	if !start.Before(end) {
		return fmt.Errorf("start time must be before end time")
	}

	// Проверка конфликтов, исключая текущую бронь
	var conflictExists bool
	conflictQuery := `SELECT EXISTS (SELECT 1 FROM bookings WHERE resource_id = $1 AND ( start_time < $3 AND end_time > $2 ) AND booking_id != $4)`
	err = tx.QueryRow(conflictQuery, resourceID, start, end, id).Scan(&conflictExists)
	if err != nil {
		return err
	}
	if conflictExists {
		return fmt.Errorf("booking conflict with existing reservation")
	}

	// Формируем динамический UPDATE
	setValues := []string{}
	args := []interface{}{}
	argId := 1

	if input.Resource_id != nil {
		setValues = append(setValues, fmt.Sprintf("resource_id=$%d", argId))
		args = append(args, *input.Resource_id)
		argId++
	}
	if input.Start != nil {
		setValues = append(setValues, fmt.Sprintf("start_time=$%d", argId))
		args = append(args, *input.Start)
		argId++
	}
	if input.End != nil {
		setValues = append(setValues, fmt.Sprintf("end_time=$%d", argId))
		args = append(args, *input.End)
		argId++
	}

	if len(setValues) == 0 {
		// Нет изменений
		return nil
	}

	query := fmt.Sprintf("UPDATE bookings SET %s WHERE booking_id=$%d", strings.Join(setValues, ", "), argId)
	args = append(args, id)

	_, err = tx.Exec(query, args...)
	return err
}

func (r *BookingPostgres) DeleteBookingById(id int) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE booking_id = $1", bookingsTable)

	_, err := r.db.Exec(query, id)
	return err
}
