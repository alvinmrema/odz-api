package social

type TipsterSummaryResponse struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	IsFollowing bool   `json:"is_following"`
}

type PostResponse struct {
	ID            string                 `json:"id"`
	Tipster       TipsterSummaryResponse `json:"tipster"`
	BetslipID     *string                `json:"betslip_id,omitempty"`
	Content       string                 `json:"content"`
	ImageURL      *string                `json:"image_url,omitempty"`
	PostType      string                 `json:"post_type"`
	Status        string                 `json:"status"`
	LikeCount     int                    `json:"like_count"`
	CommentCount  int                    `json:"comment_count"`
	LikedByViewer bool                   `json:"liked_by_viewer"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
}

type CommentUserResponse struct {
	UserID    string  `json:"user_id"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

type CommentResponse struct {
	ID            string              `json:"id"`
	PostID        string              `json:"post_id"`
	ParentID      *string             `json:"parent_id,omitempty"`
	User          CommentUserResponse `json:"user"`
	Content       string              `json:"content"`
	LikeCount     int                 `json:"like_count"`
	LikedByViewer bool                `json:"liked_by_viewer"`
	CreatedAt     string              `json:"created_at"`
	UpdatedAt     string              `json:"updated_at"`
}

type FollowResponse struct {
	ID            string `json:"id"`
	TipsterUserID string `json:"tipster_user_id"`
	DisplayName   string `json:"display_name"`
	CreatedAt     string `json:"created_at"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type PostListResponse struct {
	Posts      []PostResponse `json:"posts"`
	Pagination Pagination     `json:"pagination"`
}

type CommentListResponse struct {
	Comments   []CommentResponse `json:"comments"`
	Pagination Pagination        `json:"pagination"`
}

type FollowListResponse struct {
	Follows    []FollowResponse `json:"follows"`
	Pagination Pagination       `json:"pagination"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type PostEnvelope struct {
	Error   bool         `json:"error"`
	Message string       `json:"message"`
	Data    PostResponse `json:"data"`
}

type PostListEnvelope struct {
	Error   bool             `json:"error"`
	Message string           `json:"message"`
	Data    PostListResponse `json:"data"`
}

type CommentEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    CommentResponse `json:"data"`
}

type CommentListEnvelope struct {
	Error   bool                `json:"error"`
	Message string              `json:"message"`
	Data    CommentListResponse `json:"data"`
}

type FollowListEnvelope struct {
	Error   bool               `json:"error"`
	Message string             `json:"message"`
	Data    FollowListResponse `json:"data"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}
