package service

import (
	"errors"
	"maryland/internal/model"
	"maryland/internal/repository"
)

type SliderService struct {
	repo repository.Slider
}

func NewSliderService(repo repository.Slider) *SliderService {
	return &SliderService{repo: repo}
}

// sliders
func (s *SliderService) Create(data model.SliderInput) error {
	return s.repo.Create(data)
}

func (s *SliderService) GetAll() ([]model.GetSlider, error) {
	return s.repo.GetAll()
}

func (s *SliderService) GetById(id int) (model.GetSlider, error) {
	return s.repo.GetById(id)
}

func (s *SliderService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *SliderService) Update(data model.UpdateSliderInput, id int) error {
	if data.Title == "" && data.Description == "" && data.ImageURL == "" && data.OrderNumber <= 0 {
		return errors.New("at least one field must be provided for update")
	}
	return s.repo.Update(data, id)
}
