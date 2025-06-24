package service

import (
	"errors"
	"maryland/internal/model"
	"maryland/internal/repository"
)

type TradingTopicService struct {
	repo repository.TradingTopic
}

type ImageCollectionService struct {
	repo repository.ImageCollection
}

type GlobalAgencyService struct {
	repo repository.GlobalAgency
}

type ProductInfoService struct {
	repo repository.ProductInfo
}

func NewTradingTopicService(repo repository.TradingTopic) *TradingTopicService {
	return &TradingTopicService{repo: repo}
}

func NewImageCollectionService(repo repository.ImageCollection) *ImageCollectionService {
	return &ImageCollectionService{repo: repo}
}

func NewGlobalAgencyService(repo repository.GlobalAgency) *GlobalAgencyService {
	return &GlobalAgencyService{repo: repo}
}

func NewProductInfoService(repo repository.ProductInfo) *ProductInfoService {
	return &ProductInfoService{repo: repo}
}

// trading_topics
func (s *TradingTopicService) Create(data model.TradingTopic) error {
	return s.repo.Create(data)
}

func (s *TradingTopicService) Get() (model.TradingTopic, error) {
	return s.repo.Get()
}

func (s *TradingTopicService) Update(data model.UpdateTradingTopicInput) error {
	if data.Title == "" && data.Question == "" && data.TextTitle == "" && data.Description == "" && data.ImageURL == "" {
		return errors.New("at least one field must be provided for update")
	}
	return s.repo.Update(data)
}

func (s *TradingTopicService) Delete() error {
	return s.repo.Delete()
}

// image_collection
func (s *ImageCollectionService) Create(data model.ImageCollection) error {
	return s.repo.Create(data)
}

func (s *ImageCollectionService) GetAll() ([]model.GetImageCollection, error) {
	return s.repo.GetAll()
}

func (s *ImageCollectionService) GetById(id int) (model.GetImageCollection, error) {
	return s.repo.GetById(id)
}

func (s *ImageCollectionService) Update(data model.UpdateImageCollectionInput, id int) error {
	if data.ImageURL == "" && data.OrderNumber <= 0 {
		return errors.New("at least one field must be provided for update")
	}
	return s.repo.Update(data, id)
}

func (s *ImageCollectionService) Delete(id int) error {
	return s.repo.Delete(id)
}

// global_agencies
func (s *GlobalAgencyService) Create(data model.GlobalAgency) error {
	return s.repo.Create(data)
}

func (s *GlobalAgencyService) Get() (model.GlobalAgency, error) {
	return s.repo.Get()
}

func (s *GlobalAgencyService) Update(data model.UpdateGlobalAgency) error {
	if data.Title == "" && data.Description == "" {
		return errors.New("at least one field must be provided for update")
	}
	return s.repo.Update(data)
}

func (s *GlobalAgencyService) Delete() error {
	return s.repo.Delete()
}

// products
func (s *ProductInfoService) Create(data model.Product) error {
	return s.repo.Create(data)
}

func (s *ProductInfoService) GetAll() ([]model.GetProduct, error) {
	return s.repo.GetAll()
}

func (s *ProductInfoService) GetById(id int) (model.GetProduct, error) {
	return s.repo.GetById(id)
}

func (s *ProductInfoService) Update(data model.UpdateProductInput, id int) error {
	if data.NumOfProducts == "" && data.Title == "" && data.ImageURL == "" {
		return errors.New("at least one field must be provided for update")
	}
	return s.repo.Update(data, id)
}

func (s *ProductInfoService) Delete(id int) error {
	return s.repo.Delete(id)
}
