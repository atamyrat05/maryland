package model

type AboutUs struct {
	Question    string `form:"question" binding:"required"`
	Title       string `form:"title" binding:"required"`
	Description string `form:"description" binding:"required"`
	ImageURL    string 
}

type GetAboutUs struct {
	Question    string `json:"question" db:"question"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	ImageURL    string `json:"image_url" db:"image_url"`
}

type UpdateAboutUsInput struct {
	Question    string `form:"question"`
	Title       string `form:"title"`
	Description string `form:"description"`
	ImageURL    string 
}