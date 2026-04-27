package bookmakers

import "context"

type Store interface {
	ListActive(ctx context.Context, filter ListFilter) ([]Bookmaker, int, error)
}
