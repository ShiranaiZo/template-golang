package dto

type CreateContactRequest struct {
	Name           string `json:"name" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
	WhatsappNumber string `json:"whatsapp_number" binding:"required"`
	Subject        string `json:"subject" binding:"required"`
	Message        string `json:"message" binding:"required"`
}

type UpdateContactStatusRequest struct {
	Status int `json:"status" binding:"required,min=0,max=2"`
}
