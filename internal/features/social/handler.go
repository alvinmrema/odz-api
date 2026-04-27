package social

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/features/tipsters"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	base                 *httpbase.Base
	service              *Service
	requireAccessToken   func(http.Handler) http.Handler
	requireActiveTipster func(http.Handler) http.Handler
	authenticateToken    func(string) (*auth.AccessTokenClaims, error)
}

func NewHandler(
	base *httpbase.Base,
	service *Service,
	requireAccessToken func(http.Handler) http.Handler,
	requireActiveTipster func(http.Handler) http.Handler,
	authenticateToken func(string) (*auth.AccessTokenClaims, error),
) *Handler {
	return &Handler{
		base:                 base,
		service:              service,
		requireAccessToken:   requireAccessToken,
		requireActiveTipster: requireActiveTipster,
		authenticateToken:    authenticateToken,
	}
}

// Social godoc
//
//	@Summary		List social feed
//	@Description	It returns published tipster posts. Use following_only=true to show only followed tipsters.
//	@Tags			Social
//	@Produce		json
//	@Param			following_only	query		bool	false	"Show only posts from followed tipsters"
//	@Param			limit			query		int		false	"Number of posts to return"
//	@Param			offset			query		int		false	"Number of posts to skip"
//	@Success		200				{object}	social.PostListEnvelope
//	@Router			/social/feed [get]
func (h *Handler) ListFeed(w http.ResponseWriter, r *http.Request) {
	viewerUserID, err := h.optionalAuthenticatedUserID(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}
	followingOnly, err := parseOptionalBool(r.URL.Query().Get("following_only"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	limit, offset, err := paginationFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListFeed(r.Context(), viewerUserID, followingOnly, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		List tipster posts
//	@Description	It returns published posts for one active tipster.
//	@Tags			Social
//	@Produce		json
//	@Param			tipsterUserID	path		string	true	"Tipster user ID"
//	@Param			limit			query		int		false	"Number of posts to return"
//	@Param			offset			query		int		false	"Number of posts to skip"
//	@Success		200				{object}	social.PostListEnvelope
//	@Router			/social/tipsters/{tipsterUserID}/posts [get]
func (h *Handler) ListTipsterPosts(w http.ResponseWriter, r *http.Request) {
	tipsterUserID, err := uuid.Parse(chi.URLParam(r, "tipsterUserID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrTipsterNotFound, http.StatusNotFound)
		return
	}
	viewerUserID, err := h.optionalAuthenticatedUserID(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}
	limit, offset, err := paginationFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListTipsterPosts(r.Context(), tipsterUserID, viewerUserID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		Create tipster post
//	@Description	It creates a social post for the authenticated active tipster.
//	@Tags			Social
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			payload	body		social.CreatePostRequest	true	"Create post payload"
//	@Success		200		{object}	social.PostEnvelope
//	@Router			/social/posts [post]
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	profile, err := tipsters.ProfileFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	var payload CreatePostRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.CreatePost(r.Context(), profile.UserID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		Get post
//	@Description	It returns one published social post.
//	@Tags			Social
//	@Produce		json
//	@Param			postID	path		string	true	"Post ID"
//	@Success		200		{object}	social.PostEnvelope
//	@Router			/social/posts/{postID} [get]
func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	postID, err := uuid.Parse(chi.URLParam(r, "postID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}
	viewerUserID, err := h.optionalAuthenticatedUserID(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetPost(r.Context(), postID, viewerUserID)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		Create comment
//	@Description	It creates a comment or reply on a published post.
//	@Tags			Social
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			postID	path		string						true	"Post ID"
//	@Param			payload	body		social.CreateCommentRequest	true	"Create comment payload"
//	@Success		200		{object}	social.CommentEnvelope
//	@Router			/social/posts/{postID}/comments [post]
func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}
	postID, err := uuid.Parse(chi.URLParam(r, "postID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	var payload CreateCommentRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.CreateComment(r.Context(), userID, postID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		List comments
//	@Description	It lists comments for a published post.
//	@Tags			Social
//	@Produce		json
//	@Param			postID	path		string	true	"Post ID"
//	@Param			limit	query		int		false	"Number of comments to return"
//	@Param			offset	query		int		false	"Number of comments to skip"
//	@Success		200		{object}	social.CommentListEnvelope
//	@Router			/social/posts/{postID}/comments [get]
func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	postID, err := uuid.Parse(chi.URLParam(r, "postID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}
	viewerUserID, err := h.optionalAuthenticatedUserID(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}
	limit, offset, err := paginationFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListComments(r.Context(), postID, viewerUserID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		Follow tipster
//	@Description	It follows an active tipster for the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			tipsterUserID	path		string	true	"Tipster user ID"
//	@Success		200				{object}	social.MessageEnvelope
//	@Router			/social/tipsters/{tipsterUserID}/follow [post]
func (h *Handler) FollowTipster(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}
	tipsterUserID, err := uuid.Parse(chi.URLParam(r, "tipsterUserID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrTipsterNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.FollowTipster(r.Context(), userID, tipsterUserID)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		Unfollow tipster
//	@Description	It removes a tipster follow for the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			tipsterUserID	path		string	true	"Tipster user ID"
//	@Success		200				{object}	social.MessageEnvelope
//	@Router			/social/tipsters/{tipsterUserID}/follow [delete]
func (h *Handler) UnfollowTipster(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}
	tipsterUserID, err := uuid.Parse(chi.URLParam(r, "tipsterUserID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrTipsterNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.UnfollowTipster(r.Context(), userID, tipsterUserID)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		List followed tipsters
//	@Description	It returns tipsters followed by the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			limit	query		int	false	"Number of follows to return"
//	@Param			offset	query		int	false	"Number of follows to skip"
//	@Success		200		{object}	social.FollowListEnvelope
//	@Router			/social/follows/me [get]
func (h *Handler) ListFollowing(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}
	limit, offset, err := paginationFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListFollowing(r.Context(), userID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Social godoc
//
//	@Summary		Like post
//	@Description	It likes a published post for the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			postID	path		string	true	"Post ID"
//	@Success		200		{object}	social.MessageEnvelope
//	@Router			/social/posts/{postID}/like [post]
func (h *Handler) LikePost(w http.ResponseWriter, r *http.Request) {
	h.postLikeAction(w, r, true)
}

// Social godoc
//
//	@Summary		Unlike post
//	@Description	It removes a post like for the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			postID	path		string	true	"Post ID"
//	@Success		200		{object}	social.MessageEnvelope
//	@Router			/social/posts/{postID}/like [delete]
func (h *Handler) UnlikePost(w http.ResponseWriter, r *http.Request) {
	h.postLikeAction(w, r, false)
}

// Social godoc
//
//	@Summary		Like comment
//	@Description	It likes a comment for the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			commentID	path		string	true	"Comment ID"
//	@Success		200			{object}	social.MessageEnvelope
//	@Router			/social/comments/{commentID}/like [post]
func (h *Handler) LikeComment(w http.ResponseWriter, r *http.Request) {
	h.commentLikeAction(w, r, true)
}

// Social godoc
//
//	@Summary		Unlike comment
//	@Description	It removes a comment like for the authenticated user.
//	@Tags			Social
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			commentID	path		string	true	"Comment ID"
//	@Success		200			{object}	social.MessageEnvelope
//	@Router			/social/comments/{commentID}/like [delete]
func (h *Handler) UnlikeComment(w http.ResponseWriter, r *http.Request) {
	h.commentLikeAction(w, r, false)
}

func (h *Handler) postLikeAction(w http.ResponseWriter, r *http.Request, like bool) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}
	postID, err := uuid.Parse(chi.URLParam(r, "postID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	var response MessageResponse
	if like {
		response, err = h.service.LikePost(r.Context(), postID, userID)
	} else {
		response, err = h.service.UnlikePost(r.Context(), postID, userID)
	}
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func (h *Handler) commentLikeAction(w http.ResponseWriter, r *http.Request, like bool) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}
	commentID, err := uuid.Parse(chi.URLParam(r, "commentID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	var response MessageResponse
	if like {
		response, err = h.service.LikeComment(r.Context(), commentID, userID)
	} else {
		response, err = h.service.UnlikeComment(r.Context(), commentID, userID)
	}
	if err != nil {
		h.base.ErrorJSON(w, err, socialErrorStatus(err))
		return
	}
	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func authenticatedUserID(r *http.Request) (uuid.UUID, bool) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		return uuid.UUID{}, false
	}
	return claims.UserID, true
}

func authErrorFromContext(r *http.Request) error {
	_, err := auth.AuthenticatedClaimsFromContext(r.Context())
	return err
}

func (h *Handler) optionalAuthenticatedUserID(r *http.Request) (*uuid.UUID, error) {
	if h.authenticateToken == nil {
		return nil, nil
	}
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return nil, nil
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return nil, auth.ErrInvalidAccessToken
	}
	claims, err := h.authenticateToken(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, err
	}
	userID := claims.UserID
	return &userID, nil
}

func paginationFromQuery(r *http.Request) (int, int, error) {
	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		return 0, 0, err
	}
	offset, err := parseOptionalNonNegativeInt(r.URL.Query().Get("offset"))
	if err != nil {
		return 0, 0, err
	}
	return limit, offset, nil
}

func parseOptionalNonNegativeInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, ErrInvalidPagination
	}
	return parsed, nil
}

func parseOptionalBool(value string) (bool, error) {
	if value == "" {
		return false, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, ErrInvalidFilter
	}
	return parsed, nil
}

func socialErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrTipsterNotFound), errors.Is(err, ErrBetslipNotFound), errors.Is(err, ErrCommentParentNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInvalidPagination), errors.Is(err, ErrInvalidFilter), errors.Is(err, ErrInvalidPostType), errors.Is(err, ErrInvalidPostStatus):
		return http.StatusBadRequest
	case errors.Is(err, ErrCannotFollowSelf):
		return http.StatusConflict
	case errors.Is(err, ErrAuthenticationRequired):
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}
