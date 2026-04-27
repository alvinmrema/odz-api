package tipsters

import (
	"context"
	"errors"
)

type profileContextKey struct{}

func withProfile(ctx context.Context, profile *Profile) context.Context {
	return context.WithValue(ctx, profileContextKey{}, profile)
}

func ProfileFromContext(ctx context.Context) (*Profile, error) {
	profile, ok := ctx.Value(profileContextKey{}).(*Profile)
	if !ok || profile == nil {
		return nil, errors.New("tipster profile missing from context")
	}

	return profile, nil
}
