package repository

import (
	"errors"
	"fmt"
	"maryland/internal/model"
	"strings"

	"github.com/jmoiron/sqlx"
)

type OrgProductRepository struct {
	db *sqlx.DB
}

func NewOrgProductRepository(db *sqlx.DB) *OrgProductRepository {
	return &OrgProductRepository{db: db}
}

func (r *OrgProductRepository) Create(data model.OrgProduct) error {
	query := `INSERT INTO org_products (title, description, image_url)
			VALUES ($1,$2,$3)`
	_, err := r.db.Exec(query, data.Title, data.Description, data.ImageURL)
	return err
}

func (r *OrgProductRepository) GetAll() ([]model.GetOrgProduct, error) {
	var data []model.GetOrgProduct
	query := `SELECT id, title, description, image_url FROM org_products ORDER BY id`
	err := r.db.Select(&data, query)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (r *OrgProductRepository) GetById(id int) (model.GetOrgProduct, error) {
	var data model.GetOrgProduct
	query := `SELECT image_url FROM org_products WHERE id=$1`
	err := r.db.Get(&data, query, id)
	if err != nil {
		return model.GetOrgProduct{}, err
	}
	return data, nil
}

func (r *OrgProductRepository) Update(data model.UpdateOrgProductInput, id int) error {
	setValue := make([]string, 0)
	args := make([]interface{}, 0)
	argsId := 1

	if len(data.Title) != 0 {
		setValue = append(setValue, fmt.Sprintf("title=$%d", argsId))
		args = append(args, data.Title)
		argsId++
	}

	if len(data.Description) != 0 {
		setValue = append(setValue, fmt.Sprintf("description=$%d", argsId))
		args = append(args, data.Description)
		argsId++
	}

	if len(data.ImageURL) != 0 {
		setValue = append(setValue, fmt.Sprintf("image_url=$%d", argsId))
		args = append(args, data.ImageURL)
		argsId++
	}

	if len(setValue) == 0 {
		return errors.New("no data provided to update")
	}

	setQuery := strings.Join(setValue, ", ")
	query := fmt.Sprintf("UPDATE org_products SET %s WHERE id=$%d", setQuery, argsId)
	args = append(args, id)

	result, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	san, _ := result.RowsAffected()
	if san == 0 {
		return errors.New("data not found")
	}
	return err
}

func (r *OrgProductRepository) Delete(id int) error {
	query := `DELETE FROM org_products WHERE id=$1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	san, _ := result.RowsAffected()
	if san == 0 {
		return errors.New("data not found")
	}
	return nil
}
