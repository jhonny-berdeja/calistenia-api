package dto

type CreateUserRequest struct {
	Name     string `json:"name" example:"Ana"`
	LastName string `json:"last_name" example:"Gomez"`
	Email    string `json:"email" example:"ana@example.com"`
	Phone    string `json:"phone" example:"1155550000"`
	Password string `json:"password" example:"secret123"`
}
