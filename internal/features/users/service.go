package users

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
		now:   time.Now,
	}
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (UserResponse, error) {
	user, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}
	if user.Status == StatusSuspended {
		return UserResponse{}, ErrSuspendedUser
	}

	return userResponse(*user), nil
}

func (s *Service) UpdateMe(ctx context.Context, userID uuid.UUID, req UpdateMeRequest) (UserResponse, error) {
	if req.Username == nil && req.Email == nil && req.AvatarURL == nil {
		return UserResponse{}, ErrNoFieldsToUpdate
	}

	currentUser, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}
	if currentUser.Status == StatusSuspended {
		return UserResponse{}, ErrSuspendedUser
	}

	update := ProfileUpdate{
		UserID:    userID,
		Username:  req.Username,
		Email:     req.Email,
		AvatarURL: req.AvatarURL,
		UpdatedAt: s.now().UTC(),
	}

	if err := s.store.UpdateProfile(ctx, update); err != nil {
		return UserResponse{}, err
	}

	return s.GetMe(ctx, userID)
}

func userResponse(user User) UserResponse {
	return UserResponse{
		ID:            user.ID.String(),
		Username:      user.Username,
		Phone:         user.Phone,
		PhoneVerified: user.PhoneVerified,
		Email:         user.Email,
		EmailVerified: user.EmailVerified,
		Status:        string(user.Status),
		AvatarURL:     user.AvatarURL,
	}
}
