package service

import (
	"errors"
	"maryland/internal/model"
	"maryland/internal/repository"
)

type AboutUsService struct {
	repo repository.AboutUs
}

func NewAboutUsService(repo repository.AboutUs) *AboutUsService {
	return &AboutUsService{repo: repo}
}

func (s *AboutUsService) Create(data model.AboutUs) error {
	return s.repo.Create(data)
}

func (s *AboutUsService) Get() (model.GetAboutUs, error) {
	return s.repo.Get()
}

func (s *AboutUsService) Update(data model.UpdateAboutUsInput) error {
	if data.Title == "" && data.Question == "" && data.Description == "" && data.ImageURL == "" {
		return errors.New("at least one field must be provided for update")
	}
	return s.repo.Update(data)
}

func (s *AboutUsService) Delete() error {
	return s.repo.Delete()
}
