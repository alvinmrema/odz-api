package admintipsters

type CreateTipsterRequest struct {
	UserID       string  `json:"user_id" validate:"required"`
	DisplayName  string  `json:"display_name" validate:"required,min=3,max=100"`
	Bio          *string `json:"bio,omitempty" validate:"omitempty,max=500"`
	CategorySlug *string `json:"category_slug,omitempty" validate:"omitempty,max=50"`
}

type UpdateTipsterStatusRequest struct {
	Status TipsterStatus `json:"status" validate:"required,oneof=issued active suspended revoked"`
}
