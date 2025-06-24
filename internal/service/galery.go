package service

import (
	"errors"
	"maryland/internal/model"
	"maryland/internal/repository"
	"maryland/utils"
	"mime/multipart"
	"path/filepath"
	"strings"
)

type GaleryService struct {
	repo repository.Galery
}

func NewGaleryService(repo repository.Galery) *GaleryService {
	return &GaleryService{repo: repo}
}

func (s *GaleryService) Create(file *multipart.FileHeader) (string, error) {
	var data model.Galery
	var err error
	var fileURL string

	w := 0
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == ".jpg" || ext == ".jpeg" || ext == ".svg" || ext == ".png" || ext == ".webp" {
		w = 1
		fileURL, err = utils.CreateFile(file)
		if err != nil {
			return "", err
		}
	}
	if ext == ".mp4" || ext == ".avi" || ext == ".mov" || ext == ".mkv" || ext == ".webm" || ext == ".mpg" || ext == ".mpeg" || ext == ".3gp" {
		w = 1
		fileURL, err = utils.ConvertVideoFilesToHLS(file)
		if err != nil {
			return "", err
		}
	}
	if w != 1 {
		return "", errors.New("invalid file")
	}

	data.File_URL = fileURL

	return fileURL, s.repo.Create(data)
}

func (s *GaleryService) GetAll() ([]model.Galery, error) {
	return s.repo.GetAll()
}

func (s *GaleryService) Delete(id int) error {
	return s.repo.Delete(id)
}
