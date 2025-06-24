package repository

import (
	"errors"
	"fmt"
	"maryland/internal/model"
	"strings"

	"github.com/jmoiron/sqlx"
)

type AboutUsRepository struct {
	db *sqlx.DB
}

func NewAboutUsRepository(db *sqlx.DB) *AboutUsRepository {
	return &AboutUsRepository{db: db}
}

func (r *AboutUsRepository) Create(data model.AboutUs) error {
	query := `INSERT INTO about_us (title, question, description, image_url) 
			VALUES ($1,$2,$3,$4)`
	_, err := r.db.Exec(query, data.Title, data.Question, data.Description, data.ImageURL)
	return err
}

func (r *AboutUsRepository) Get() (model.GetAboutUs, error) {
	var data model.GetAboutUs
	query := `SELECT title, question, description, image_url FROM about_us`
	err := r.db.Get(&data, query)
	if err != nil {
		return model.GetAboutUs{}, err
	}
	return data, nil
}

func (r *AboutUsRepository) Update(data model.UpdateAboutUsInput) error {
	setValue := make([]string, 0)
	args := make([]interface{}, 0)
	argsId := 1

	if len(data.Title) != 0 {
		setValue = append(setValue, fmt.Sprintf("title=$%d", argsId))
		args = append(args, data.Title)
		argsId++
	}
	if len(data.Question) != 0 {
		setValue = append(setValue, fmt.Sprintf("question=$%d", argsId))
		args = append(args, data.Question)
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
	query := fmt.Sprintf("UPDATE about_us SET %s", setQuery)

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

func (r *AboutUsRepository) Delete() error {
	query := `DELETE FROM about_us`
	_, err := r.db.Exec(query)
	return err
}
