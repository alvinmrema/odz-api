package bookmakers

import (
	"context"
	"strings"
	"time"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) ListActive(ctx context.Context, query string, limit, offset int) (BookmakerListResponse, error) {
	filter := ListFilter{
		Limit:  normalizeListLimit(limit),
		Offset: normalizeListOffset(offset),
	}
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		filter.Query = &trimmed
	}

	bookmakers, total, err := s.store.ListActive(ctx, filter)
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
		response.Bookmakers = append(response.Bookmakers, BookmakerResponse{
			ID:         bookmaker.ID.String(),
			Name:       bookmaker.Name,
			Code:       bookmaker.Code,
			WebsiteURL: bookmaker.WebsiteURL,
			LogoURL:    bookmaker.LogoURL,
			IsActive:   bookmaker.IsActive,
			CreatedAt:  bookmaker.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt:  bookmaker.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}

	return response, nil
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
