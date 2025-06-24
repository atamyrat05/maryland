package service

import (
	"maryland/internal/model"
	"maryland/internal/repository"
)

type OrgProductService struct {
	repo repository.OrgProduct
}

func NewOrgProductService(repo repository.OrgProduct) *OrgProductService {
	return &OrgProductService{repo: repo}
}

func (s *OrgProductService) Create(data model.OrgProduct) error {
	return s.repo.Create(data)
}

func (s *OrgProductService) GetAll() ([]model.GetOrgProduct, error) {
	return s.repo.GetAll()
}

func (s *OrgProductService) GetById(id int) (model.GetOrgProduct, error) {
	return s.repo.GetById(id)
}
func (s *OrgProductService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *OrgProductService) Update(data model.UpdateOrgProductInput, id int) error {
	return s.repo.Update(data, id)
}
