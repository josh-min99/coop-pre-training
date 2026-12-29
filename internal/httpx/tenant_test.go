package httpx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/josh-min99/coop-pre-training/internal/httpx"
)

func TestParseCompanyID(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		set     bool
		wantID  int64
		wantErr error
	}{
		{name: "valid integer", header: "1", set: true, wantID: 1},
		{name: "valid with whitespace", header: " 42 ", set: true, wantID: 42},
		{name: "missing header", set: false, wantErr: httpx.ErrMissingCompanyID},
		{name: "blank header", header: "   ", set: true, wantErr: httpx.ErrMissingCompanyID},
		{name: "non-numeric", header: "abc", set: true, wantErr: httpx.ErrInvalidCompanyID},
		{name: "zero", header: "0", set: true, wantErr: httpx.ErrInvalidCompanyID},
		{name: "negative", header: "-5", set: true, wantErr: httpx.ErrInvalidCompanyID},
		{name: "overflow", header: "9223372036854775808", set: true, wantErr: httpx.ErrInvalidCompanyID},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.set {
				req.Header.Set(httpx.HeaderCompanyID, tc.header)
			}

			got, err := httpx.ParseCompanyID(req)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantID {
				t.Fatalf("expected company ID %d, got %d", tc.wantID, got)
			}
		})
	}
}

func TestCompanyIDContext(t *testing.T) {
	if _, ok := httpx.CompanyIDFromContext(context.Background()); ok {
		t.Fatal("expected absent company ID in empty context")
	}

	ctx := httpx.WithCompanyID(context.Background(), 7)
	got, ok := httpx.CompanyIDFromContext(ctx)
	if !ok {
		t.Fatal("expected company ID to be present in context")
	}
	if got != 7 {
		t.Fatalf("expected company ID 7, got %d", got)
	}
}
