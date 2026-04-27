package users

type UserResponse struct {
	ID            string  `json:"id"`
	Username      string  `json:"username"`
	Phone         string  `json:"phone"`
	PhoneVerified bool    `json:"phone_verified"`
	Email         *string `json:"email,omitempty"`
	EmailVerified bool    `json:"email_verified"`
	Status        string  `json:"status"`
	AvatarURL     *string `json:"avatar_url,omitempty"`
}

type UserEnvelope struct {
	Error   bool         `json:"error"`
	Message string       `json:"message"`
	Data    UserResponse `json:"data"`
}
