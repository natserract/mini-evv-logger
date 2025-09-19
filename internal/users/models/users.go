package models

type UserReadModel struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	PhoneNumber    string `json:"phone_number"`
	WhatsappNumber string `json:"whatsapp_number"`
	AvatarUrl      string `json:"avatar_url"`
}
