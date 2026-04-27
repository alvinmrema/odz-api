package adminusers

type CreateUserRequest struct {
	Username  string  `json:"username" validate:"required,min=3,max=50"`
	Phone     string  `json:"phone" validate:"required,e164"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email,max=255"`
	AvatarURL *string `json:"avatar_url,omitempty" validate:"omitempty,url"`
	Status    Status  `json:"status" validate:"omitempty,oneof=pending active suspended"`
}

type UpdateUserRequest struct {
	Username  *string `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	Phone     *string `json:"phone,omitempty" validate:"omitempty,e164"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email,max=255"`
	AvatarURL *string `json:"avatar_url,omitempty" validate:"omitempty,url"`
	Status    *Status `json:"status,omitempty" validate:"omitempty,oneof=pending active suspended"`
}
