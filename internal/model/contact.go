package model

type Contact struct {
	Title        string `json:"title" binding:"required" db:"title1"`
	AddressTitle string `json:"address_title" binding:"required" db:"title2"`
	Address      string `json:"address" binding:"required" db:"address"`
	Email1       string `json:"email1" binding:"required" db:"email1"`
	Email2       string `json:"email2" db:"email2"`
	PhoneTitle   string `json:"phone_title" binding:"required" db:"title3"`
	Phone        string `json:"phone" binding:"required" db:"phone"`
	Instagram    string `json:"instagram" binding:"required" db:"instagram"`
	Telegram     string `json:"telegram" binding:"required" db:"telegram"`
	Whatsapp     string `json:"whatsapp" binding:"required" db:"whatsapp"`
}

type UpdateContactInput struct {
	Title        string `json:"title"`
	AddressTitle string `json:"address_title"`
	Address      string `json:"address"`
	Email1       string `json:"email1"`
	Email2       string `json:"email2"`
	PhoneTitle   string `json:"phone_title"`
	Phone        string `json:"phone"`
	Instagram    string `json:"instagram"`
	Telegram     string `json:"telegram"`
	Whatsapp     string `json:"whatsapp"`
}

type GetContactForWeb struct {
	Address   string `json:"address" db:"address"`
	Email1    string `json:"email1" db:"email1"`
	Phone     string `json:"phone" db:"phone"`
	Instagram string `json:"instagram" db:"instagram"`
	Telegram  string `json:"telegram" db:"telegram"`
	Whatsapp  string `json:"whatsapp" db:"whatsapp"`
}

// logo
type Logo struct {
	ImageURL1   string
	ImageURL2   string
	Description string `form:"description" binding:"required"`
}

type GetLogo struct {
	ImageURL1   string `json:"image_url1" db:"image_url1"`
	ImageURL2   string `json:"image_url2" db:"image_url2"`
	Description string `json:"description" db:"description"`
}

type DeleteLogo struct {
	ImageURL1 string `db:"image_url1"`
	ImageURL2 string `db:"image_url2"`
}

type UpdateLogoInput struct {
	ImageURL1   string
	ImageURL2   string
	Description string `form:"description"`
}

// contact input
type ContactInput struct {
	Id          int    `json:"id" db:"id"`
	Name        string `json:"name" binding:"required" db:"name"`
	CompanyName string `json:"company_name" binding:"required" db:"company_name"`
	Email       string `json:"email" binding:"required" db:"email"`
	Subject     string `json:"subject" binding:"required" db:"subject"`
	Message     string `json:"message" binding:"required" db:"message"`
}
