package social

type CreatePostRequest struct {
	BetslipID *string `json:"betslip_id,omitempty" validate:"omitempty,uuid"`
	Content   string  `json:"content" validate:"required,min=1,max=2000"`
	ImageURL  *string `json:"image_url,omitempty" validate:"omitempty,url,max=1000"`
	PostType  string  `json:"post_type" validate:"omitempty,oneof=general tip"`
	Status    string  `json:"status" validate:"omitempty,oneof=published"`
}

type CreateCommentRequest struct {
	ParentID *string `json:"parent_id,omitempty" validate:"omitempty,uuid"`
	Content  string  `json:"content" validate:"required,min=1,max=1000"`
}
