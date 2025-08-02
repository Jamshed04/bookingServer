package repository

import (
	"Prog"
	"fmt"
	"github.com/jmoiron/sqlx"
)

type AuthPostgres struct {
	db *sqlx.DB
}

func NewAuthPostgres(db *sqlx.DB) *AuthPostgres {
	return &AuthPostgres{db: db}
}

func (r *AuthPostgres) CreateUser(user Prog.User) (int, error) {
	var user_id int

	query := fmt.Sprintf("INSERT INTO %s (name, email, password_hash) values ($1, $2, $3) RETURNING user_id", usersTable)
	row := r.db.QueryRow(query, user.Name, user.Email, user.Password)

	if err := row.Scan(&user_id); err != nil {
		return 0, err
	}

	return user_id, nil
}

func (r *AuthPostgres) GetUser(email, password string) (Prog.User, error) {
	var user Prog.User
	query := fmt.Sprintf("SELECT user_id, role FROM %s WHERE email=$1 AND password_hash=$2", usersTable)
	err := r.db.Get(&user, query, email, password)

	return user, err
}
