package repository

import (
	"errors"
	"fmt"
	"maryland/internal/model"
	"maryland/utils"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

type ContactRepository struct {
	db *sqlx.DB
}

func NewContactRepository(db *sqlx.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

// contact
func (r *ContactRepository) Create(data model.Contact) error {
	query := `INSERT INTO contact (title1, title2, title3, address, email1, email2, phone, instagram, telegram, whatsapp) 
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	_, err := r.db.Exec(query, data.Title, data.AddressTitle, data.PhoneTitle, data.Address, data.Email1, data.Email2, data.Phone, data.Instagram, data.Telegram, data.Whatsapp)
	return err
}

func (r *ContactRepository) Get() (model.Contact, error) {
	var data model.Contact
	query := `SELECT title1, title2, title3, address, email1, email2, phone, instagram, telegram, whatsapp FROM contact`
	err := r.db.Get(&data, query)
	if err != nil {
		return model.Contact{}, err
	}
	return data, nil
}

func (r *ContactRepository) Update(data model.UpdateContactInput) error {
	setValue := make([]string, 0)
	args := make([]interface{}, 0)
	argsId := 1

	if len(data.Title) != 0 {
		setValue = append(setValue, fmt.Sprintf("title1=$%d", argsId))
		args = append(args, data.Title)
		argsId++
	}
	if len(data.AddressTitle) != 0 {
		setValue = append(setValue, fmt.Sprintf("title2=$%d", argsId))
		args = append(args, data.AddressTitle)
		argsId++
	}
	if len(data.PhoneTitle) != 0 {
		setValue = append(setValue, fmt.Sprintf("title3=$%d", argsId))
		args = append(args, data.PhoneTitle)
		argsId++
	}
	if len(data.Address) != 0 {
		setValue = append(setValue, fmt.Sprintf("address=$%d", argsId))
		args = append(args, data.Address)
		argsId++
	}
	if len(data.Email1) != 0 {
		setValue = append(setValue, fmt.Sprintf("email1=$%d", argsId))
		args = append(args, data.Email1)
		argsId++
	}
	if len(data.Email2) != 0 {
		setValue = append(setValue, fmt.Sprintf("email2=$%d", argsId))
		args = append(args, data.Email2)
		argsId++
	}
	if len(data.Phone) != 0 {
		setValue = append(setValue, fmt.Sprintf("phone=$%d", argsId))
		args = append(args, data.Phone)
		argsId++
	}
	if len(data.Instagram) != 0 {
		setValue = append(setValue, fmt.Sprintf("instagram=$%d", argsId))
		args = append(args, data.Instagram)
		argsId++
	}
	if len(data.Telegram) != 0 {
		setValue = append(setValue, fmt.Sprintf("telegram=$%d", argsId))
		args = append(args, data.Telegram)
		argsId++
	}
	if len(data.Whatsapp) != 0 {
		setValue = append(setValue, fmt.Sprintf("whatsapp=$%d", argsId))
		args = append(args, data.Whatsapp)
		argsId++
	}

	if len(setValue) == 0 {
		return errors.New("no data provided to update")
	}

	setQuery := strings.Join(setValue, ", ")
	query := fmt.Sprintf("UPDATE contact SET %s", setQuery)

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

func (r *ContactRepository) Delete() error {
	query := `DELETE FROM contact`
	_, err := r.db.Exec(query)
	return err
}

func (r *ContactRepository) GetForWeb() (model.GetContactForWeb, error) {
	var data model.GetContactForWeb
	query := `SELECT address, email1, phone, instagram, telegram, whatsapp FROM contact`
	err := r.db.Get(&data, query)
	if err != nil {
		return model.GetContactForWeb{}, err
	}
	return data, nil
}

// logo
func (r *ContactRepository) CreateLogo(data model.Logo) error {
	query := `INSERT INTO logo (image_url1, image_url2, description)
			VALUES ($1,$2,$3)`
	_, err := r.db.Exec(query, data.ImageURL1, data.ImageURL2, data.Description)
	return err
}

func (r *ContactRepository) GetLogo() (model.GetLogo, error) {
	var data model.GetLogo
	query := `SELECT image_url1, image_url2, description FROM logo`
	err := r.db.Get(&data, query)
	if err != nil {
		return model.GetLogo{}, err
	}
	return data, nil
}

func (r *ContactRepository) UpdateLogo(data model.UpdateLogoInput) error {
	setValue := make([]string, 0)
	args := make([]interface{}, 0)
	argsId := 1

	if len(data.ImageURL1) != 0 {
		setValue = append(setValue, fmt.Sprintf("image_url1=$%d", argsId))
		args = append(args, data.ImageURL1)
		argsId++
	}

	if len(data.ImageURL2) != 0 {
		setValue = append(setValue, fmt.Sprintf("image_url2=$%d", argsId))
		args = append(args, data.ImageURL2)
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
	query := fmt.Sprintf("UPDATE logo SET %s", setQuery)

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

func (r *ContactRepository) DeleteLogo() error {
	var data model.DeleteLogo

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	ImageURLQuery := `SELECT image_url1, image_url2 FROM logo`
	err = tx.QueryRow(ImageURLQuery).Scan(&data.ImageURL1, &data.ImageURL2)
	if err != nil {
		tx.Rollback()
		return err
	}

	query := `DELETE FROM logo`
	_, err = tx.Exec(query)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err = utils.RemoveFile(data.ImageURL1); err != nil {
		logrus.Printf("error: %s", err.Error())
		tx.Rollback()
	}

	if err = utils.RemoveFile(data.ImageURL2); err != nil {
		logrus.Printf("error: %s", err.Error())
		tx.Rollback()
	}

	return tx.Commit()
}

// contact_commentary
func (r *ContactRepository) CreateCommentary(data model.ContactInput) error {
	query := `INSERT INTO contact_input (name, company_name, email, subject, message) 
			VALUES ($1,$2,$3,$4,$5)`
	_, err := r.db.Exec(query, data.Name, data.CompanyName, data.Email, data.Subject, data.Message)
	return err
}

func (r *ContactRepository) GetCommentary() ([]model.ContactInput, error) {
	var data []model.ContactInput
	query := `SELECT id, name, company_name, email, subject, message FROM contact_input`
	err := r.db.Select(&data, query)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (r *ContactRepository) DeleteCommentary(id int) error {
	query := `DELETE FROM contact_input WHERE id=$1`
	_, err := r.db.Exec(query, id)
	return err
}
