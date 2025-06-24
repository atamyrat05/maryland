package repository

import (
	"maryland/internal/model"
	"maryland/utils"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

type GaleryRepository struct {
	db *sqlx.DB
}

func NewGaleryRepository(db *sqlx.DB) *GaleryRepository {
	return &GaleryRepository{db: db}
}

func (r *GaleryRepository) Create(data model.Galery) error {
	query := `INSERT INTO galery (file_url) VALUES ($1)`
	_, err := r.db.Exec(query, data.File_URL)
	return err
}

func (r *GaleryRepository) GetAll() ([]model.Galery, error) {
	var data []model.Galery
	query := `SELECT id, file_url FROM galery`
	err := r.db.Select(&data, query)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (r *GaleryRepository) Delete(id int) error {
	var fileURL string

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	ImageURLQuery := `SELECT file_url FROM galery WHERE id=$1`
	err = tx.QueryRow(ImageURLQuery, id).Scan(&fileURL)
	if err != nil {
		tx.Rollback()
		return err
	}

	query := `DELETE FROM galery WHERE id=$1`
	_, err = tx.Exec(query, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	if strings.HasPrefix(fileURL, "/uploads/videos/") {
		if err = utils.RemoveVideo(fileURL); err != nil {
			logrus.Printf("error: %s", err.Error())
			tx.Rollback()
		}
	} else {
		if err = utils.RemoveFile(fileURL); err != nil {
			logrus.Printf("error: %s", err.Error())
			tx.Rollback()
		}
	}

	return tx.Commit()
}
