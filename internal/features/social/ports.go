package social

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Store interface {
	ActiveTipsterExists(ctx context.Context, tipsterUserID uuid.UUID) (bool, error)
	PublishedBetslipBelongsToTipster(ctx context.Context, betslipID, tipsterUserID uuid.UUID) (bool, error)
	InsertPost(ctx context.Context, post CreatePost) error
	GetPostByID(ctx context.Context, postID uuid.UUID, viewerUserID *uuid.UUID) (*Post, error)
	ListPosts(ctx context.Context, filter PostListFilter) ([]Post, int, error)
	InsertComment(ctx context.Context, comment CreateComment) error
	GetCommentByID(ctx context.Context, commentID uuid.UUID, viewerUserID *uuid.UUID) (*Comment, error)
	ListComments(ctx context.Context, filter CommentListFilter) ([]Comment, int, error)
	ParentCommentBelongsToPost(ctx context.Context, parentID, postID uuid.UUID) (bool, error)
	FollowTipster(ctx context.Context, followID, followerID, tipsterUserID uuid.UUID, createdAt time.Time) error
	UnfollowTipster(ctx context.Context, followerID, tipsterUserID uuid.UUID) error
	ListFollowing(ctx context.Context, filter FollowListFilter) ([]Follow, int, error)
	LikePost(ctx context.Context, likeID, postID, userID uuid.UUID, createdAt time.Time) error
	UnlikePost(ctx context.Context, postID, userID uuid.UUID) error
	LikeComment(ctx context.Context, likeID, commentID, userID uuid.UUID, createdAt time.Time) error
	UnlikeComment(ctx context.Context, commentID, userID uuid.UUID) error
}
