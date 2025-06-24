package service

import (
	"maryland/internal/model"
	"maryland/internal/repository"
	"mime/multipart"
)

type Login interface {
	GenerateToken(userInput model.UserInput) (string, error)
	ParseToken(token string) (int, error)
}

type Slider interface {
	Create(data model.SliderInput) error
	GetAll() ([]model.GetSlider, error)
	GetById(id int) (model.GetSlider, error)
	Delete(id int) error
	Update(data model.UpdateSliderInput, id int) error
}

type TradingTopic interface {
	Create(data model.TradingTopic) error
	Get() (model.TradingTopic, error)
	Update(data model.UpdateTradingTopicInput) error
	Delete() error
}

type ImageCollection interface {
	Create(data model.ImageCollection) error
	GetAll() ([]model.GetImageCollection, error)
	GetById(id int) (model.GetImageCollection, error)
	Delete(id int) error
	Update(data model.UpdateImageCollectionInput, id int) error
}

type GlobalAgency interface {
	Create(data model.GlobalAgency) error
	Get() (model.GlobalAgency, error)
	Update(data model.UpdateGlobalAgency) error
	Delete() error
}

type ProductInfo interface {
	Create(data model.Product) error
	GetAll() ([]model.GetProduct, error)
	GetById(id int) (model.GetProduct, error)
	Delete(id int) error
	Update(data model.UpdateProductInput, id int) error
}

type AboutUs interface {
	Create(data model.AboutUs) error
	Get() (model.GetAboutUs, error)
	Update(data model.UpdateAboutUsInput) error
	Delete() error
}

type OrgProduct interface {
	Create(data model.OrgProduct) error
	GetAll() ([]model.GetOrgProduct, error)
	GetById(id int) (model.GetOrgProduct, error)
	Delete(id int) error
	Update(data model.UpdateOrgProductInput, id int) error
}

type Galery interface {
	Create(file *multipart.FileHeader) (string, error)
	GetAll() ([]model.Galery, error)
	Delete(id int) error
}

type Contact interface {
	Create(data model.Contact) error
	Get() (model.Contact, error)
	GetForWeb() (model.GetContactForWeb, error)
	Update(data model.UpdateContactInput) error
	Delete() error

	CreateLogo(data model.Logo) error
	GetLogo() (model.GetLogo, error)
	UpdateLogo(data model.UpdateLogoInput) error
	DeleteLogo() error

	CreateCommentary(data model.ContactInput) error
	GetCommentary() ([]model.ContactInput, error)
	DeleteCommentary(id int) error
}

type Service struct {
	Login
	Slider
	ImageCollection
	TradingTopic
	GlobalAgency
	ProductInfo
	AboutUs
	OrgProduct
	Galery
	Contact
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		Login:           NewLoginService(repo.Login),
		Slider:          NewSliderService(repo.Slider),
		TradingTopic:    NewTradingTopicService(repo.TradingTopic),
		ImageCollection: NewImageCollectionService(repo.ImageCollection),
		GlobalAgency:    NewGlobalAgencyService(repo.GlobalAgency),
		ProductInfo:     NewProductInfoService(repo.ProductInfo),
		AboutUs:         NewAboutUsService(repo.AboutUs),
		OrgProduct:      NewOrgProductService(repo.OrgProduct),
		Galery:          NewGaleryService(repo.Galery),
		Contact:         NewContactService(repo.Contact),
	}
}
