package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadCredentials(t *testing.T) {
	tests := []struct {
		name           string
		mediaTypeValue string
		body           string
		wantStatus     int
	}{
		{
			name:           "tooLarge",
			mediaTypeValue: "application/json",
			body:           `{"email":"test@example.com", "password":"` + strings.Repeat("A", 8*1024) + `"}`,
			wantStatus:     http.StatusRequestEntityTooLarge,
		},
		{
			name:           "unsupportedMediaType",
			mediaTypeValue: "text/plain",
			body:           "test",
			wantStatus:     http.StatusUnsupportedMediaType,
		},
		{
			name:           "extraJSON",
			mediaTypeValue: "application/json",
			body:           `{"email":"test@example.com", "password":"Qwerty123!"}{"email":"test@example.com", "password":"Qwerty123!"}`,
			wantStatus:     http.StatusBadRequest,
		},
		{
			name:           "brokenJSON",
			mediaTypeValue: "application/json",
			body:           `{"email":test@example.c`,
			wantStatus:     http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.mediaTypeValue)
			rr := httptest.NewRecorder()
			_, ok := readCredentials(rr, req)
			if ok {
				t.Fatal("readCredentials accepted invalid request")
			}

			if rr.Code != tt.wantStatus {
				t.Errorf("status: got %d; want %d", rr.Code, tt.wantStatus)
				return
			}
		})
	}
}
