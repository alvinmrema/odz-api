package tipsters

type UpdateMeRequest struct {
	DisplayName  *string `json:"display_name,omitempty" validate:"omitempty,min=3,max=100"`
	Bio          *string `json:"bio,omitempty" validate:"omitempty,max=500"`
	CategorySlug *string `json:"category_slug,omitempty" validate:"omitempty,max=50"`
}

type PublicListQuery struct {
	Q            string
	CategorySlug string
	Verified     *bool
	Limit        int
	Offset       int
}
