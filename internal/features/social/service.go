package social

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type Service struct {
	store   Store
	now     func() time.Time
	newUUID func() (uuid.UUID, error)
}

func NewService(store Store) *Service {
	return &Service{
		store:   store,
		now:     time.Now,
		newUUID: uuid.NewV7,
	}
}

func (s *Service) CreatePost(ctx context.Context, tipsterUserID uuid.UUID, req CreatePostRequest) (PostResponse, error) {
	exists, err := s.store.ActiveTipsterExists(ctx, tipsterUserID)
	if err != nil {
		return PostResponse{}, err
	}
	if !exists {
		return PostResponse{}, ErrTipsterNotFound
	}

	postType := PostType(strings.TrimSpace(req.PostType))
	if postType == "" {
		postType = PostTypeGeneral
	}
	if postType != PostTypeGeneral && postType != PostTypeTip {
		return PostResponse{}, ErrInvalidPostType
	}

	status := PostStatus(strings.TrimSpace(req.Status))
	if status == "" {
		status = PostStatusPublished
	}
	if status != PostStatusPublished {
		return PostResponse{}, ErrInvalidPostStatus
	}

	var betslipID *uuid.UUID
	if req.BetslipID != nil && strings.TrimSpace(*req.BetslipID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*req.BetslipID))
		if err != nil {
			return PostResponse{}, ErrBetslipNotFound
		}
		belongs, err := s.store.PublishedBetslipBelongsToTipster(ctx, parsed, tipsterUserID)
		if err != nil {
			return PostResponse{}, err
		}
		if !belongs {
			return PostResponse{}, ErrBetslipNotFound
		}
		betslipID = &parsed
	}

	postID, err := s.newUUID()
	if err != nil {
		return PostResponse{}, err
	}
	now := s.now().UTC()
	post := CreatePost{
		ID:            postID,
		TipsterUserID: tipsterUserID,
		BetslipID:     betslipID,
		Content:       strings.TrimSpace(req.Content),
		ImageURL:      trimmedNullable(req.ImageURL),
		PostType:      postType,
		Status:        status,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.InsertPost(ctx, post); err != nil {
		return PostResponse{}, err
	}

	created, err := s.store.GetPostByID(ctx, postID, &tipsterUserID)
	if err != nil {
		return PostResponse{}, err
	}
	return postResponse(*created), nil
}

func (s *Service) GetPost(ctx context.Context, postID uuid.UUID, viewerUserID *uuid.UUID) (PostResponse, error) {
	post, err := s.store.GetPostByID(ctx, postID, viewerUserID)
	if err != nil {
		return PostResponse{}, err
	}
	return postResponse(*post), nil
}

func (s *Service) ListFeed(ctx context.Context, viewerUserID *uuid.UUID, followingOnly bool, limit, offset int) (PostListResponse, error) {
	if followingOnly && viewerUserID == nil {
		return PostListResponse{}, ErrAuthenticationRequired
	}
	filter, err := buildPostListFilter(viewerUserID, nil, followingOnly, limit, offset)
	if err != nil {
		return PostListResponse{}, err
	}
	return s.listPosts(ctx, filter)
}

func (s *Service) ListTipsterPosts(ctx context.Context, tipsterUserID uuid.UUID, viewerUserID *uuid.UUID, limit, offset int) (PostListResponse, error) {
	filter, err := buildPostListFilter(viewerUserID, &tipsterUserID, false, limit, offset)
	if err != nil {
		return PostListResponse{}, err
	}
	return s.listPosts(ctx, filter)
}

func (s *Service) CreateComment(ctx context.Context, userID, postID uuid.UUID, req CreateCommentRequest) (CommentResponse, error) {
	if _, err := s.store.GetPostByID(ctx, postID, &userID); err != nil {
		return CommentResponse{}, err
	}

	var parentID *uuid.UUID
	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*req.ParentID))
		if err != nil {
			return CommentResponse{}, ErrCommentParentNotFound
		}
		belongs, err := s.store.ParentCommentBelongsToPost(ctx, parsed, postID)
		if err != nil {
			return CommentResponse{}, err
		}
		if !belongs {
			return CommentResponse{}, ErrCommentParentNotFound
		}
		parentID = &parsed
	}

	commentID, err := s.newUUID()
	if err != nil {
		return CommentResponse{}, err
	}
	now := s.now().UTC()
	comment := CreateComment{
		ID:        commentID,
		PostID:    postID,
		ParentID:  parentID,
		UserID:    userID,
		Content:   strings.TrimSpace(req.Content),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.InsertComment(ctx, comment); err != nil {
		return CommentResponse{}, err
	}

	created, err := s.store.GetCommentByID(ctx, commentID, &userID)
	if err != nil {
		return CommentResponse{}, err
	}
	return commentResponse(*created), nil
}

func (s *Service) ListComments(ctx context.Context, postID uuid.UUID, viewerUserID *uuid.UUID, limit, offset int) (CommentListResponse, error) {
	if _, err := s.store.GetPostByID(ctx, postID, viewerUserID); err != nil {
		return CommentListResponse{}, err
	}
	if limit < 0 || offset < 0 {
		return CommentListResponse{}, ErrInvalidPagination
	}
	filter := CommentListFilter{
		ViewerUserID: viewerUserID,
		PostID:       postID,
		Limit:        normalizeLimit(limit),
		Offset:       offset,
	}
	comments, total, err := s.store.ListComments(ctx, filter)
	if err != nil {
		return CommentListResponse{}, err
	}
	response := CommentListResponse{
		Comments: make([]CommentResponse, 0, len(comments)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, comment := range comments {
		response.Comments = append(response.Comments, commentResponse(comment))
	}
	return response, nil
}

func (s *Service) FollowTipster(ctx context.Context, followerID, tipsterUserID uuid.UUID) (MessageResponse, error) {
	if followerID == tipsterUserID {
		return MessageResponse{}, ErrCannotFollowSelf
	}
	exists, err := s.store.ActiveTipsterExists(ctx, tipsterUserID)
	if err != nil {
		return MessageResponse{}, err
	}
	if !exists {
		return MessageResponse{}, ErrTipsterNotFound
	}
	followID, err := s.newUUID()
	if err != nil {
		return MessageResponse{}, err
	}
	if err := s.store.FollowTipster(ctx, followID, followerID, tipsterUserID, s.now().UTC()); err != nil {
		return MessageResponse{}, err
	}
	return MessageResponse{Message: "tipster followed"}, nil
}

func (s *Service) UnfollowTipster(ctx context.Context, followerID, tipsterUserID uuid.UUID) (MessageResponse, error) {
	if err := s.store.UnfollowTipster(ctx, followerID, tipsterUserID); err != nil {
		return MessageResponse{}, err
	}
	return MessageResponse{Message: "tipster unfollowed"}, nil
}

func (s *Service) ListFollowing(ctx context.Context, userID uuid.UUID, limit, offset int) (FollowListResponse, error) {
	if limit < 0 || offset < 0 {
		return FollowListResponse{}, ErrInvalidPagination
	}
	filter := FollowListFilter{
		FollowerID: userID,
		Limit:      normalizeLimit(limit),
		Offset:     offset,
	}
	follows, total, err := s.store.ListFollowing(ctx, filter)
	if err != nil {
		return FollowListResponse{}, err
	}
	response := FollowListResponse{
		Follows: make([]FollowResponse, 0, len(follows)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, follow := range follows {
		response.Follows = append(response.Follows, followResponse(follow))
	}
	return response, nil
}

func (s *Service) LikePost(ctx context.Context, postID, userID uuid.UUID) (MessageResponse, error) {
	if _, err := s.store.GetPostByID(ctx, postID, &userID); err != nil {
		return MessageResponse{}, err
	}
	likeID, err := s.newUUID()
	if err != nil {
		return MessageResponse{}, err
	}
	if err := s.store.LikePost(ctx, likeID, postID, userID, s.now().UTC()); err != nil {
		return MessageResponse{}, err
	}
	return MessageResponse{Message: "post liked"}, nil
}

func (s *Service) UnlikePost(ctx context.Context, postID, userID uuid.UUID) (MessageResponse, error) {
	if err := s.store.UnlikePost(ctx, postID, userID); err != nil {
		return MessageResponse{}, err
	}
	return MessageResponse{Message: "post unliked"}, nil
}

func (s *Service) LikeComment(ctx context.Context, commentID, userID uuid.UUID) (MessageResponse, error) {
	if _, err := s.store.GetCommentByID(ctx, commentID, &userID); err != nil {
		return MessageResponse{}, err
	}
	likeID, err := s.newUUID()
	if err != nil {
		return MessageResponse{}, err
	}
	if err := s.store.LikeComment(ctx, likeID, commentID, userID, s.now().UTC()); err != nil {
		return MessageResponse{}, err
	}
	return MessageResponse{Message: "comment liked"}, nil
}

func (s *Service) UnlikeComment(ctx context.Context, commentID, userID uuid.UUID) (MessageResponse, error) {
	if err := s.store.UnlikeComment(ctx, commentID, userID); err != nil {
		return MessageResponse{}, err
	}
	return MessageResponse{Message: "comment unliked"}, nil
}

func (s *Service) listPosts(ctx context.Context, filter PostListFilter) (PostListResponse, error) {
	posts, total, err := s.store.ListPosts(ctx, filter)
	if err != nil {
		return PostListResponse{}, err
	}
	response := PostListResponse{
		Posts: make([]PostResponse, 0, len(posts)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, post := range posts {
		response.Posts = append(response.Posts, postResponse(post))
	}
	return response, nil
}

func buildPostListFilter(viewerUserID, tipsterUserID *uuid.UUID, followingOnly bool, limit, offset int) (PostListFilter, error) {
	if limit < 0 || offset < 0 {
		return PostListFilter{}, ErrInvalidPagination
	}
	return PostListFilter{
		ViewerUserID:  viewerUserID,
		TipsterUserID: tipsterUserID,
		FollowingOnly: followingOnly,
		Limit:         normalizeLimit(limit),
		Offset:        offset,
	}, nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	if limit > maxListLimit {
		return maxListLimit
	}
	return limit
}

func trimmedNullable(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
