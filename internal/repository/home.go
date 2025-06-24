package repository

import (
	"errors"
	"fmt"
	"maryland/internal/model"
	"strings"

	"github.com/jmoiron/sqlx"
)

type TradingTopicRepository struct {
	db *sqlx.DB
}

type ImageCollectionRepository struct {
	db *sqlx.DB
}

type GlobalAgencyRepository struct {
	db *sqlx.DB
}

type ProductInfoRepository struct {
	db *sqlx.DB
}

func NewTradingTopicRepository(db *sqlx.DB) *TradingTopicRepository {
	return &TradingTopicRepository{db: db}
}

func NewImageCollectionRepository(db *sqlx.DB) *ImageCollectionRepository {
	return &ImageCollectionRepository{db: db}
}

func NewGlobalAgencyRepository(db *sqlx.DB) *GlobalAgencyRepository {
	return &GlobalAgencyRepository{db: db}
}

func NewProductInfoRepository(db *sqlx.DB) *ProductInfoRepository {
	return &ProductInfoRepository{db: db}
}

// trading_topics
func (r *TradingTopicRepository) Create(data model.TradingTopic) error {
	query := `INSERT INTO trading_topics (title, question, text_title, description, image_url) 
			VALUES ($1,$2,$3,$4,$5)`
	_, err := r.db.Exec(query, data.Title, data.Question, data.TextTitle, data.Description, data.ImageURL)
	return err
}

func (r *TradingTopicRepository) Get() (model.TradingTopic, error) {
	var topics model.TradingTopic
	query := `SELECT title, question, text_title, description, image_url FROM trading_topics`
	err := r.db.Get(&topics, query)
	if err != nil {
		return model.TradingTopic{}, err
	}
	return topics, nil
}

func (r *TradingTopicRepository) Update(data model.UpdateTradingTopicInput) error {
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
	if len(data.TextTitle) != 0 {
		setValue = append(setValue, fmt.Sprintf("text_title=$%d", argsId))
		args = append(args, data.TextTitle)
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
	query := fmt.Sprintf("UPDATE trading_topics SET %s", setQuery)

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

func (r *TradingTopicRepository) Delete() error {
	query := `DELETE FROM trading_topics`
	_, err := r.db.Exec(query)
	return err
}

// image_collection
func (r *ImageCollectionRepository) Create(data model.ImageCollection) error {
	var count int
	countQuery := `SELECT COUNT(*) FROM image_collection`
	err := r.db.Get(&count, countQuery)
	if err != nil {
		return err
	}

	query := `INSERT INTO image_collection (image_url, order_number)
			VALUES ($1,$2)`
	_, err = r.db.Exec(query, data.ImageURL, count+1)
	return err
}

func (r *ImageCollectionRepository) GetAll() ([]model.GetImageCollection, error) {
	var images []model.GetImageCollection
	query := `SELECT id, image_url, order_number FROM image_collection ORDER BY order_number`
	err := r.db.Select(&images, query)
	if err != nil {
		return nil, err
	}
	return images, nil
}

func (r *ImageCollectionRepository) GetById(id int) (model.GetImageCollection, error) {
	var image model.GetImageCollection
	query := `SELECT image_url FROM image_collection WHERE id=$1`
	err := r.db.Get(&image, query, id)
	if err != nil {
		return model.GetImageCollection{}, err
	}
	return image, nil
}

func (r *ImageCollectionRepository) Delete(id int) error {
	query := `DELETE FROM image_collection WHERE id=$1`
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

func (r *ImageCollectionRepository) Update(data model.UpdateImageCollectionInput, id int) error {
	setValue := make([]string, 0)
	args := make([]interface{}, 0)
	argsId := 1

	if len(data.ImageURL) != 0 {
		setValue = append(setValue, fmt.Sprintf("image_url=$%d", argsId))
		args = append(args, data.ImageURL)
		argsId++
	}
	if data.OrderNumber > 0 {
		setValue = append(setValue, fmt.Sprintf("order_number=$%d", argsId))
		args = append(args, data.OrderNumber)
		argsId++

		var data2 model.GetImageCollection
		query := `SELECT order_number FROM image_collection WHERE id=$1`
		err := r.db.Get(&data2, query, id)
		if err != nil {
			return err
		}

		UpdateQuery := `UPDATE image_collection SET order_number=$1 WHERE order_number=$2`
		_, err = r.db.Exec(UpdateQuery, data2.OrderNumber, data.OrderNumber)
		if err != nil {
			return err
		}
	}

	if len(setValue) == 0 {
		return errors.New("no data provided to update")
	}

	setQuery := strings.Join(setValue, ", ")
	query := fmt.Sprintf("UPDATE image_collection SET %s WHERE id=$%d", setQuery, argsId)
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

// global_agencies
func (r *GlobalAgencyRepository) Create(data model.GlobalAgency) error {
	query := `INSERT INTO global_agencies (title, description) 
			VALUES ($1,$2)`
	_, err := r.db.Exec(query, data.Title, data.Description)
	return err
}

func (r *GlobalAgencyRepository) Get() (model.GlobalAgency, error) {
	var data model.GlobalAgency
	query := `SELECT title, description FROM global_agencies`
	err := r.db.Get(&data, query)
	if err != nil {
		return model.GlobalAgency{}, err
	}
	return data, nil
}

func (r *GlobalAgencyRepository) Update(data model.UpdateGlobalAgency) error {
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

	if len(setValue) == 0 {
		return errors.New("no data provided to update")
	}

	setQuery := strings.Join(setValue, ", ")
	query := fmt.Sprintf("UPDATE global_agencies SET %s", setQuery)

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

func (r *GlobalAgencyRepository) Delete() error {
	query := `DELETE FROM global_agencies`
	_, err := r.db.Exec(query)
	return err
}

// product
func (r *ProductInfoRepository) Create(data model.Product) error {
	query := `INSERT INTO products (num_of_products, title, image_url)
			VALUES ($1,$2,$3)`
	_, err := r.db.Exec(query, data.NumOfProducts, data.Title, data.ImageURL)
	return err
}

func (r *ProductInfoRepository) GetAll() ([]model.GetProduct, error) {
	var data []model.GetProduct
	query := `SELECT id, num_of_products, title, image_url FROM products ORDER BY id`
	err := r.db.Select(&data, query)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (r *ProductInfoRepository) GetById(id int) (model.GetProduct, error) {
	var data model.GetProduct
	query := `SELECT image_url FROM products WHERE id=$1`
	err := r.db.Get(&data, query, id)
	if err != nil {
		return model.GetProduct{}, err
	}
	return data, nil
}

func (r *ProductInfoRepository) Update(data model.UpdateProductInput, id int) error {
	setValue := make([]string, 0)
	args := make([]interface{}, 0)
	argsId := 1

	if len(data.NumOfProducts) != 0 {
		setValue = append(setValue, fmt.Sprintf("num_of_products=$%d", argsId))
		args = append(args, data.NumOfProducts)
		argsId++
	}

	if len(data.Title) != 0 {
		setValue = append(setValue, fmt.Sprintf("title=$%d", argsId))
		args = append(args, data.Title)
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
	query := fmt.Sprintf("UPDATE products SET %s WHERE id=$%d", setQuery, argsId)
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

func (r *ProductInfoRepository) Delete(id int) error {
	query := `DELETE FROM products WHERE id=$1`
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
