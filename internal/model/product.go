package model

type OrgProduct struct {
	Title       string `form:"title" binding:"required"`
	Description string `form:"description" binding:"required"`
	ImageURL    string
}

type GetOrgProduct struct {
	Id          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	ImageURL    string `json:"image_url" db:"image_url"`
}

type UpdateOrgProductInput struct {
	Title       string `form:"title"`
	Description string `form:"description"`
	ImageURL    string
}
