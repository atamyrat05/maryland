package service

import (
	"maryland/internal/model"
	"maryland/internal/repository"
)

type ContactService struct {
	repo repository.Contact
}

func NewContactService(repo repository.Contact) *ContactService {
	return &ContactService{repo: repo}
}

func (s *ContactService) Create(data model.Contact) error {
	return s.repo.Create(data)
}
func (s *ContactService) Get() (model.Contact, error) {
	return s.repo.Get()
}

func (s *ContactService) GetForWeb() (model.GetContactForWeb, error) {
	return s.repo.GetForWeb()
}

func (s *ContactService) Update(data model.UpdateContactInput) error {
	return s.repo.Update(data)
}

func (s *ContactService) Delete() error {
	return s.repo.Delete()
}

// logo
func (s *ContactService) CreateLogo(data model.Logo) error {
	return s.repo.CreateLogo(data)
}
func (s *ContactService) GetLogo() (model.GetLogo, error) {
	return s.repo.GetLogo()
}
func (s *ContactService) UpdateLogo(data model.UpdateLogoInput) error {
	return s.repo.UpdateLogo(data)
}
func (s *ContactService) DeleteLogo() error {
	return s.repo.DeleteLogo()
}

// contact commentary
func (s *ContactService) CreateCommentary(data model.ContactInput) error {
	return s.repo.CreateCommentary(data)
}

func (s *ContactService) GetCommentary() ([]model.ContactInput, error) {
	return s.repo.GetCommentary()
}

func (s *ContactService) DeleteCommentary(id int) error {
	return s.repo.DeleteCommentary(id)
}
