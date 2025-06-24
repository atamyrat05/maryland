package model

type SliderInput struct {
	Title       string `form:"title"`
	Description string `form:"description"`
	ImageURL    string
}

type GetSlider struct {
	Id          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	ImageURL    string `json:"image_url" db:"image_url"`
	OrderNumber int    `json:"order_number" db:"order_number"`
}

type UpdateSliderInput struct {
	Title       string `form:"title"`
	Description string `form:"description"`
	ImageURL    string
	OrderNumber int `form:"order_number"`
}
