package service

import (
	"Prog"
	"Prog/pkg/repository"
	"database/sql"
	"errors"
	"fmt"
)

type ResourceService struct {
	repo repository.Resource
}

func NewResourceService(repo repository.Resource) *ResourceService {
	return &ResourceService{repo: repo}
}

func (s *ResourceService) CreateResource(resource Prog.Resource) (int, error) {
	return s.repo.CreateResource(resource)
}

func (s *ResourceService) GetAllResources() ([]Prog.Resource, error) {
	return s.repo.GetAllResources()
}

func (s *ResourceService) GetResourceById(id int) (Prog.Resource, error) {
	return s.repo.GetResourceById(id)
}

func (s *ResourceService) DeleteResourceById(id int) error {
	_, err := s.repo.GetResourceById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("resource with id %d not found", id)
		}
		return err
	}

	return s.repo.DeleteResourceById(id)
}

func (s *ResourceService) UpdateResource(id int, input Prog.UpdateResourceInput) error {
	if err := input.Validate(); err != nil {
		return err
	}
	return s.repo.UpdateResource(id, input)
}
