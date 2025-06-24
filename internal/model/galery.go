package model

type Galery struct {
	Id       int    `json:"id" db:"id"`
	File_URL string `json:"file_url" db:"file_url"`
}
