package adminauth

import (
	"context"
	"errors"
)

type authenticatedClaimsContextKey struct{}

func withAuthenticatedClaims(ctx context.Context, claims *AccessTokenClaims) context.Context {
	return context.WithValue(ctx, authenticatedClaimsContextKey{}, claims)
}

func ContextWithAuthenticatedClaims(ctx context.Context, claims *AccessTokenClaims) context.Context {
	return withAuthenticatedClaims(ctx, claims)
}

func AuthenticatedClaimsFromContext(ctx context.Context) (*AccessTokenClaims, error) {
	claims, ok := ctx.Value(authenticatedClaimsContextKey{}).(*AccessTokenClaims)
	if !ok || claims == nil {
		return nil, errors.New("authenticated admin access token claims missing from context")
	}

	return claims, nil
}
