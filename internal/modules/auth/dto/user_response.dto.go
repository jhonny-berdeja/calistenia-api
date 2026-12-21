package dto

// UserResponse is the user data returned to the client. It never includes the password.
type UserResponse struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	LastName string   `json:"last_name"`
	Email    string   `json:"email"`
	Phone    string   `json:"phone"`
	Roles    []string `json:"roles"`
}
