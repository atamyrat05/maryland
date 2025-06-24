package repository

import (
	"errors"
	"fmt"
	"maryland/internal/model"
	"strings"

	"github.com/jmoiron/sqlx"
)

type SliderRepository struct {
	db *sqlx.DB
}

func NewSliderRepository(db *sqlx.DB) *SliderRepository {
	return &SliderRepository{db: db}
}

func (r *SliderRepository) Create(data model.SliderInput) error {
	var count int
	countQuery := `SELECT COUNT(*) FROM sliders`
	err := r.db.Get(&count, countQuery)
	if err != nil {
		return err
	}

	query := `INSERT INTO sliders (title, description, image_url, order_number)
			VALUES ($1,$2,$3,$4)`
	_, err = r.db.Exec(query, data.Title, data.Description, data.ImageURL, count+1)
	return err
}

func (r *SliderRepository) GetAll() ([]model.GetSlider, error) {
	var sliders []model.GetSlider
	query := `SELECT id, title, description, image_url, order_number FROM sliders ORDER BY order_number`
	err := r.db.Select(&sliders, query)
	if err != nil {
		return nil, err
	}
	return sliders, nil
}

func (r *SliderRepository) GetById(id int) (model.GetSlider, error) {
	var slider model.GetSlider
	query := `SELECT image_url FROM sliders WHERE id=$1`
	err := r.db.Get(&slider, query, id)
	if err != nil {
		return model.GetSlider{}, err
	}
	return slider, nil
}

func (r *SliderRepository) Delete(id int) error {
	query := `DELETE FROM sliders WHERE id=$1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *SliderRepository) Update(data model.UpdateSliderInput, id int) error {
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
	if data.OrderNumber > 0 {
		setValue = append(setValue, fmt.Sprintf("order_number=$%d", argsId))
		args = append(args, data.OrderNumber)
		argsId++

		var slider model.GetSlider
		query := `SELECT order_number FROM sliders WHERE id=$1`
		err := r.db.Get(&slider, query, id)
		if err != nil {
			return err
		}

		UpdateQuery := `UPDATE sliders SET order_number=$1 WHERE order_number=$2`
		_, err = r.db.Exec(UpdateQuery, slider.OrderNumber, data.OrderNumber)
		if err != nil {
			return err
		}
	}

	if len(setValue) == 0 {
		return errors.New("no data provided to update")
	}

	setQuery := strings.Join(setValue, ", ")
	query := fmt.Sprintf("UPDATE sliders SET %s WHERE id=$%d", setQuery, argsId)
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
