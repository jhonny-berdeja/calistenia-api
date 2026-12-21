package dto

type UserResponse struct {
	ID       int64    `json:"id" example:"1"`
	Name     string   `json:"name" example:"Ana"`
	LastName string   `json:"last_name" example:"Gomez"`
	Email    string   `json:"email" example:"ana@example.com"`
	Phone    string   `json:"phone" example:"1155550000"`
	Roles    []string `json:"roles"`
}
