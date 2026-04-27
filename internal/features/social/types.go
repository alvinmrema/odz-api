package social

import (
	"time"

	"github.com/google/uuid"
)

type PostType string

const (
	PostTypeGeneral PostType = "general"
	PostTypeTip     PostType = "tip"
)

type PostStatus string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
)

type Post struct {
	ID               uuid.UUID
	TipsterUserID    uuid.UUID
	TipsterName      string
	BetslipID        *uuid.UUID
	Content          string
	ImageURL         *string
	PostType         PostType
	Status           PostStatus
	CreatedAt        time.Time
	UpdatedAt        time.Time
	LikeCount        int
	CommentCount     int
	LikedByViewer    bool
	FollowingTipster bool
}

type CreatePost struct {
	ID            uuid.UUID
	TipsterUserID uuid.UUID
	BetslipID     *uuid.UUID
	Content       string
	ImageURL      *string
	PostType      PostType
	Status        PostStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Comment struct {
	ID            uuid.UUID
	PostID        uuid.UUID
	ParentID      *uuid.UUID
	UserID        uuid.UUID
	Username      string
	AvatarURL     *string
	Content       string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LikeCount     int
	LikedByViewer bool
}

type CreateComment struct {
	ID        uuid.UUID
	PostID    uuid.UUID
	ParentID  *uuid.UUID
	UserID    uuid.UUID
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Follow struct {
	ID            uuid.UUID
	FollowerID    uuid.UUID
	TipsterUserID uuid.UUID
	DisplayName   string
	CreatedAt     time.Time
}

type PostListFilter struct {
	ViewerUserID  *uuid.UUID
	TipsterUserID *uuid.UUID
	FollowingOnly bool
	Limit         int
	Offset        int
}

type CommentListFilter struct {
	ViewerUserID *uuid.UUID
	PostID       uuid.UUID
	Limit        int
	Offset       int
}

type FollowListFilter struct {
	FollowerID uuid.UUID
	Limit      int
	Offset     int
}
