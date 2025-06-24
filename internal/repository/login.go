package repository

import (
	"maryland/internal/model"

	"github.com/jmoiron/sqlx"
)

type LoginRepository struct {
	db *sqlx.DB
}

func NewLoginRepository(db *sqlx.DB) *LoginRepository {
	return &LoginRepository{db: db}
}

func (l *LoginRepository) Get(login, password string) (model.User, error) {
	var user model.User
	query := `SELECT id FROM users WHERE login=$1 AND password=$2`
	err := l.db.Get(&user, query, login, password)

	return user, err
}
