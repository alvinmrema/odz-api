package adminusers

type UserResponse struct {
	ID            string  `json:"id"`
	Username      string  `json:"username"`
	Phone         string  `json:"phone"`
	PhoneVerified bool    `json:"phone_verified"`
	Email         *string `json:"email,omitempty"`
	EmailVerified bool    `json:"email_verified"`
	Status        string  `json:"status"`
	AvatarURL     *string `json:"avatar_url,omitempty"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type UserListResponse struct {
	Users      []UserResponse `json:"users"`
	Pagination Pagination     `json:"pagination"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type UserEnvelope struct {
	Error   bool         `json:"error"`
	Message string       `json:"message"`
	Data    UserResponse `json:"data"`
}

type UserListEnvelope struct {
	Error   bool             `json:"error"`
	Message string           `json:"message"`
	Data    UserListResponse `json:"data"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}
