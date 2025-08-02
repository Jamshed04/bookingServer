package repository

import (
	"Prog"
	"fmt"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
	"strings"
)

type ResourcePostgres struct {
	db *sqlx.DB
}

func NewResourcePostgres(db *sqlx.DB) *ResourcePostgres {
	return &ResourcePostgres{db: db}
}

func (r *ResourcePostgres) CreateResource(resource Prog.Resource) (int, error) {
	var id int
	query := fmt.Sprintf("INSERT INTO %s (name, description, count) VALUES ($1, $2, $3) RETURNING resource_id", resourcesTable)

	err := r.db.QueryRow(query, resource.Name, resource.Description, resource.Count).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *ResourcePostgres) GetAllResources() ([]Prog.Resource, error) {
	var resources []Prog.Resource
	query := fmt.Sprintf("SELECT resource_id, name, description, count from %s", resourcesTable)

	err := r.db.Select(&resources, query)
	return resources, err
}

func (r *ResourcePostgres) GetResourceById(id int) (Prog.Resource, error) {
	var resources Prog.Resource
	query := fmt.Sprintf("SELECT resource_id, name, description, count from %s WHERE resource_id = $1", resourcesTable)

	err := r.db.Get(&resources, query, id)
	return resources, err
}

func (r *ResourcePostgres) DeleteResourceById(id int) error {
	query := fmt.Sprintf("DELETE from %s WHERE resource_id = $1", resourcesTable)

	_, err := r.db.Exec(query, id)
	return err
}

func (r *ResourcePostgres) UpdateResource(id int, input Prog.UpdateResourceInput) error {
	setValues := make([]string, 0)
	args := make([]interface{}, 0)
	argId := 1

	if input.Name != nil {
		setValues = append(setValues, fmt.Sprintf("name=$%d", argId))
		args = append(args, *input.Name)
		argId++
	}

	if input.Description != nil {
		setValues = append(setValues, fmt.Sprintf("description=$%d", argId))
		args = append(args, *input.Description)
		argId++
	}

	if input.Count != nil {
		setValues = append(setValues, fmt.Sprintf("count=$%d", argId))
		args = append(args, *input.Count)
		argId++
	}

	setQuery := strings.Join(setValues, ", ")
	query := fmt.Sprintf("UPDATE %s SET %s WHERE resource_id = $%d", resourcesTable, setQuery, argId)

	args = append(args, id)

	logrus.Debugf("Update query: %s", query)
	logrus.Debugf("args: %s", args)

	_, err := r.db.Exec(query, args...)
	return err
}
