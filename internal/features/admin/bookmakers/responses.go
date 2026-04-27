package adminbookmakers

type BookmakerResponse struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Code       string  `json:"code"`
	WebsiteURL *string `json:"website_url,omitempty"`
	LogoURL    *string `json:"logo_url,omitempty"`
	IsActive   bool    `json:"is_active"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type BookmakerListResponse struct {
	Bookmakers []BookmakerResponse `json:"bookmakers"`
	Pagination Pagination          `json:"pagination"`
}

type BookmakerEnvelope struct {
	Error   bool              `json:"error"`
	Message string            `json:"message"`
	Data    BookmakerResponse `json:"data"`
}

type BookmakerListEnvelope struct {
	Error   bool                  `json:"error"`
	Message string                `json:"message"`
	Data    BookmakerListResponse `json:"data"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}
