package model

type User struct {
	Id       int    `json:"-" db:"id"`
	Login    string `json:"login" binding:"required" db:"login"`
	Password string `json:"password" binding:"required" db:"password"`
}

type UserInput struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}
