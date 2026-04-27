package adminusers

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store   Store
	now     func() time.Time
	newUUID func() (uuid.UUID, error)
}

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func NewService(store Store) *Service {
	return &Service{
		store:   store,
		now:     time.Now,
		newUUID: uuid.NewV7,
	}
}

func (s *Service) List(ctx context.Context, query, status string, limit, offset int) (UserListResponse, error) {
	filter := ListFilter{}
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		filter.Query = &trimmed
	}
	if trimmed := strings.TrimSpace(status); trimmed != "" {
		value := Status(trimmed)
		filter.Status = &value
	}
	filter.Limit = normalizeListLimit(limit)
	filter.Offset = normalizeListOffset(offset)

	users, total, err := s.store.List(ctx, filter)
	if err != nil {
		return UserListResponse{}, err
	}

	response := UserListResponse{
		Users: make([]UserResponse, 0, len(users)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, user := range users {
		response.Users = append(response.Users, userResponse(user))
	}

	return response, nil
}

func (s *Service) GetByID(ctx context.Context, userID uuid.UUID) (UserResponse, error) {
	user, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	return userResponse(*user), nil
}

func (s *Service) Create(ctx context.Context, adminID uuid.UUID, req CreateUserRequest, userAgent, ipAddress string) (UserResponse, error) {
	now := s.now().UTC()
	userID, err := s.newUUID()
	if err != nil {
		return UserResponse{}, err
	}

	status := req.Status
	if status == "" {
		status = StatusActive
	}

	user := CreateUser{
		ID:            userID,
		Username:      strings.TrimSpace(req.Username),
		Phone:         strings.TrimSpace(req.Phone),
		PhoneVerified: false,
		Email:         trimmedNullable(req.Email),
		EmailVerified: false,
		Status:        status,
		AvatarURL:     trimmedNullable(req.AvatarURL),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.store.Insert(ctx, user); err != nil {
		return UserResponse{}, err
	}

	created, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "user.created", &userID, map[string]any{
		"status": user.Status,
	}, userAgent, ipAddress); err != nil {
		return UserResponse{}, err
	}

	return userResponse(*created), nil
}

func (s *Service) Update(ctx context.Context, adminID, userID uuid.UUID, req UpdateUserRequest, userAgent, ipAddress string) (UserResponse, error) {
	update := UserUpdate{
		UserID:    userID,
		UpdatedAt: s.now().UTC(),
	}

	if req.Username != nil {
		value := strings.TrimSpace(*req.Username)
		update.SetUsername = true
		update.Username = &value
	}
	if req.Phone != nil {
		value := strings.TrimSpace(*req.Phone)
		update.SetPhone = true
		update.Phone = &value
	}
	if req.Email != nil {
		update.SetEmail = true
		update.Email = trimmedNullable(req.Email)
	}
	if req.AvatarURL != nil {
		update.SetAvatarURL = true
		update.AvatarURL = trimmedNullable(req.AvatarURL)
	}
	if req.Status != nil {
		update.SetStatus = true
		update.Status = req.Status
	}

	if !update.SetUsername && !update.SetPhone && !update.SetEmail && !update.SetAvatarURL && !update.SetStatus {
		return UserResponse{}, ErrNoFieldsToUpdate
	}

	before, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	if err := s.store.Update(ctx, update); err != nil {
		return UserResponse{}, err
	}

	updated, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "user.updated", &userID, map[string]any{
		"from_status": before.Status,
		"to_status":   updated.Status,
	}, userAgent, ipAddress); err != nil {
		return UserResponse{}, err
	}

	return userResponse(*updated), nil
}

func (s *Service) Delete(ctx context.Context, adminID, userID uuid.UUID, userAgent, ipAddress string) error {
	if _, err := s.store.GetByID(ctx, userID); err != nil {
		return err
	}

	if err := s.store.Delete(ctx, userID); err != nil {
		return err
	}

	return s.recordAudit(ctx, adminID, "user.deleted", &userID, nil, userAgent, ipAddress)
}

func (s *Service) recordAudit(ctx context.Context, adminID uuid.UUID, action string, resourceID *uuid.UUID, details map[string]any, userAgent, ipAddress string) error {
	id, err := s.newUUID()
	if err != nil {
		return err
	}

	var serializedDetails *string
	if details != nil {
		payload, err := json.Marshal(details)
		if err != nil {
			return err
		}
		value := string(payload)
		serializedDetails = &value
	}

	var userAgentPtr *string
	if userAgent != "" {
		userAgentPtr = &userAgent
	}

	var ipAddressPtr *string
	if ipAddress != "" {
		ipAddressPtr = &ipAddress
	}

	adminIDCopy := adminID

	return s.store.InsertAuditLog(ctx, AuditLog{
		ID:           id,
		AdminID:      &adminIDCopy,
		Action:       action,
		ResourceType: "user",
		ResourceID:   resourceID,
		Details:      serializedDetails,
		IPAddress:    ipAddressPtr,
		UserAgent:    userAgentPtr,
		CreatedAt:    s.now().UTC(),
	})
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
		CreatedAt:     user.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     user.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func normalizeListLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	if limit > maxListLimit {
		return maxListLimit
	}
	return limit
}

func normalizeListOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}
