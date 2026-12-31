package httpx

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

const HeaderCompanyID = "X-Company-ID"

var (
	ErrMissingCompanyID = errors.New("X-Company-ID header is required")
	ErrInvalidCompanyID = errors.New("X-Company-ID must be a positive integer")
)

type companyIDContextKey struct{}

func ParseCompanyID(r *http.Request) (int64, error) {
	raw := strings.TrimSpace(r.Header.Get(HeaderCompanyID))
	if raw == "" {
		return 0, ErrMissingCompanyID
	}

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidCompanyID
	}

	return id, nil
}

func WithCompanyID(ctx context.Context, companyID int64) context.Context {
	return context.WithValue(ctx, companyIDContextKey{}, companyID)
}

func CompanyIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(companyIDContextKey{}).(int64)
	return id, ok
}
