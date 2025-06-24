package model

//trading topic
type TradingTopic struct {
	Title       string `json:"title" form:"title" db:"title" binding:"required"`
	Question    string `json:"question" form:"question" db:"question" binding:"required"`
	TextTitle   string `json:"text_title" form:"text_title" db:"text_title" binding:"required"`
	Description string `json:"description" form:"description" db:"description" binding:"required"`
	ImageURL    string `json:"image_url" db:"image_url"`
}

type UpdateTradingTopicInput struct {
	Title       string `form:"title"`
	Question    string `form:"question"`
	TextTitle   string `form:"text_title"`
	Description string `form:"description"`
	ImageURL    string
}

// image collection
type ImageCollection struct {
	ImageURL string
}

type GetImageCollection struct {
	Id          int    `json:"id" db:"id"`
	ImageURL    string `json:"image_url" db:"image_url"`
	OrderNumber int    `json:"order_number" db:"order_number"`
}

type UpdateImageCollectionInput struct {
	ImageURL    string
	OrderNumber int `form:"order_number"`
}

//global_agencies
type GlobalAgency struct {
	Title       string `json:"title" form:"title" db:"title" binding:"required"`
	Description string `json:"description" form:"description" db:"description" binding:"required"`
}

type UpdateGlobalAgency struct {
	Title       string `form:"title"`
	Description string `form:"description"`
}

// product
type Product struct {
	NumOfProducts string `form:"num_of_products" binding:"required"`
	Title         string `form:"title" binding:"required"`
	ImageURL      string
}

type GetProduct struct {
	Id            int    `json:"id" db:"id"`
	NumOfProducts string `json:"num_of_products" db:"num_of_products"`
	Title         string `json:"title" db:"title"`
	ImageURL      string `json:"image_url" db:"image_url"`
}

type UpdateProductInput struct {
	NumOfProducts string `form:"num_of_products"`
	Title         string `form:"title"`
	ImageURL      string
}
