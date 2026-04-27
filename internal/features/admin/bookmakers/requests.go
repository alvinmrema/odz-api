package adminbookmakers

type CreateBookmakerRequest struct {
	Name       string  `json:"name" validate:"required,max=100"`
	Code       string  `json:"code" validate:"required,max=50"`
	WebsiteURL *string `json:"website_url,omitempty" validate:"omitempty,url"`
	LogoURL    *string `json:"logo_url,omitempty" validate:"omitempty,url"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

type UpdateBookmakerRequest struct {
	Name       *string `json:"name,omitempty" validate:"omitempty,max=100"`
	Code       *string `json:"code,omitempty" validate:"omitempty,max=50"`
	WebsiteURL *string `json:"website_url,omitempty" validate:"omitempty,url"`
	LogoURL    *string `json:"logo_url,omitempty" validate:"omitempty,url"`
	IsActive   *bool   `json:"is_active,omitempty"`
}
