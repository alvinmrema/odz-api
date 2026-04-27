package adminbookmakers

import (
	"context"
	"encoding/json"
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

func (s *Service) List(ctx context.Context, query string, isActive *bool, limit, offset int) (BookmakerListResponse, error) {
	filter := ListFilter{
		IsActive: isActive,
		Limit:    normalizeListLimit(limit),
		Offset:   normalizeListOffset(offset),
	}
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		filter.Query = &trimmed
	}

	bookmakers, total, err := s.store.List(ctx, filter)
	if err != nil {
		return BookmakerListResponse{}, err
	}

	response := BookmakerListResponse{
		Bookmakers: make([]BookmakerResponse, 0, len(bookmakers)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, bookmaker := range bookmakers {
		response.Bookmakers = append(response.Bookmakers, bookmakerResponse(bookmaker))
	}

	return response, nil
}

func (s *Service) GetByID(ctx context.Context, bookmakerID uuid.UUID) (BookmakerResponse, error) {
	bookmaker, err := s.store.GetByID(ctx, bookmakerID)
	if err != nil {
		return BookmakerResponse{}, err
	}

	return bookmakerResponse(*bookmaker), nil
}

func (s *Service) Create(ctx context.Context, adminID uuid.UUID, req CreateBookmakerRequest, userAgent, ipAddress string) (BookmakerResponse, error) {
	now := s.now().UTC()
	bookmakerID, err := s.newUUID()
	if err != nil {
		return BookmakerResponse{}, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	bookmaker := CreateBookmaker{
		ID:         bookmakerID,
		Name:       strings.TrimSpace(req.Name),
		Code:       normalizeCode(req.Code),
		WebsiteURL: trimmedNullable(req.WebsiteURL),
		LogoURL:    trimmedNullable(req.LogoURL),
		IsActive:   isActive,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.store.Insert(ctx, bookmaker); err != nil {
		return BookmakerResponse{}, err
	}

	created, err := s.store.GetByID(ctx, bookmakerID)
	if err != nil {
		return BookmakerResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "bookmaker.created", &bookmakerID, map[string]any{
		"code":      bookmaker.Code,
		"is_active": bookmaker.IsActive,
	}, userAgent, ipAddress); err != nil {
		return BookmakerResponse{}, err
	}

	return bookmakerResponse(*created), nil
}

func (s *Service) Update(ctx context.Context, adminID, bookmakerID uuid.UUID, req UpdateBookmakerRequest, userAgent, ipAddress string) (BookmakerResponse, error) {
	update := BookmakerUpdate{
		ID:        bookmakerID,
		UpdatedAt: s.now().UTC(),
	}

	if req.Name != nil {
		value := strings.TrimSpace(*req.Name)
		update.SetName = true
		update.Name = &value
	}
	if req.Code != nil {
		value := normalizeCode(*req.Code)
		update.SetCode = true
		update.Code = &value
	}
	if req.WebsiteURL != nil {
		update.SetWebsiteURL = true
		update.WebsiteURL = trimmedNullable(req.WebsiteURL)
	}
	if req.LogoURL != nil {
		update.SetLogoURL = true
		update.LogoURL = trimmedNullable(req.LogoURL)
	}
	if req.IsActive != nil {
		update.SetIsActive = true
		update.IsActive = req.IsActive
	}

	if !update.SetName && !update.SetCode && !update.SetWebsiteURL && !update.SetLogoURL && !update.SetIsActive {
		return BookmakerResponse{}, ErrNoFieldsToUpdate
	}
	if update.SetName && (update.Name == nil || *update.Name == "") {
		return BookmakerResponse{}, ErrNoFieldsToUpdate
	}
	if update.SetCode && (update.Code == nil || *update.Code == "") {
		return BookmakerResponse{}, ErrNoFieldsToUpdate
	}

	before, err := s.store.GetByID(ctx, bookmakerID)
	if err != nil {
		return BookmakerResponse{}, err
	}

	if err := s.store.Update(ctx, update); err != nil {
		return BookmakerResponse{}, err
	}

	updated, err := s.store.GetByID(ctx, bookmakerID)
	if err != nil {
		return BookmakerResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "bookmaker.updated", &bookmakerID, map[string]any{
		"from_active": before.IsActive,
		"to_active":   updated.IsActive,
	}, userAgent, ipAddress); err != nil {
		return BookmakerResponse{}, err
	}

	return bookmakerResponse(*updated), nil
}

func (s *Service) Delete(ctx context.Context, adminID, bookmakerID uuid.UUID, userAgent, ipAddress string) error {
	if _, err := s.store.GetByID(ctx, bookmakerID); err != nil {
		return err
	}
	if err := s.store.Delete(ctx, bookmakerID); err != nil {
		return err
	}

	return s.recordAudit(ctx, adminID, "bookmaker.deleted", &bookmakerID, nil, userAgent, ipAddress)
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
		ResourceType: "bookmaker",
		ResourceID:   resourceID,
		Details:      serializedDetails,
		IPAddress:    ipAddressPtr,
		UserAgent:    userAgentPtr,
		CreatedAt:    s.now().UTC(),
	})
}

func bookmakerResponse(bookmaker Bookmaker) BookmakerResponse {
	return BookmakerResponse{
		ID:         bookmaker.ID.String(),
		Name:       bookmaker.Name,
		Code:       bookmaker.Code,
		WebsiteURL: bookmaker.WebsiteURL,
		LogoURL:    bookmaker.LogoURL,
		IsActive:   bookmaker.IsActive,
		CreatedAt:  bookmaker.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  bookmaker.UpdatedAt.UTC().Format(time.RFC3339),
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

func normalizeCode(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
