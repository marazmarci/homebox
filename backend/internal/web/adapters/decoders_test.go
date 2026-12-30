package adapters

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
	"github.com/sysadminsmedia/homebox/backend/internal/web/mid"
)

type decodeTestBody struct {
	Name         string     `json:"name"         validate:"required"`
	PurchaseDate types.Date `json:"purchaseDate"`
}

func TestAction_BodyErrors(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		status   int
		contains string
	}{
		{name: "valid", body: `{"name":"a","purchaseDate":"2026-01-02"}`, status: http.StatusOK},
		{name: "empty date", body: `{"name":"a","purchaseDate":""}`, status: http.StatusOK},
		{name: "unparsable date", body: `{"name":"a","purchaseDate":"not-a-date"}`, status: http.StatusBadRequest, contains: "not-a-date"},
		{name: "wrong type", body: `{"name":1}`, status: http.StatusBadRequest, contains: "name"},
		{name: "malformed JSON", body: `{"name":`, status: http.StatusBadRequest},
		{name: "empty body", body: ``, status: http.StatusBadRequest},
		{name: "failed validation", body: `{"name":""}`, status: http.StatusUnprocessableEntity},
	}

	action := Action(func(_ *http.Request, body decodeTestBody) (decodeTestBody, error) {
		return body, nil
	}, http.StatusOK)
	handler := mid.Errors(zerolog.Nop())(action)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/", strings.NewReader(tt.body))

			handler.ServeHTTP(rec, req)

			require.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.contains)
		})
	}
}
