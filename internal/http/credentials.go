package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maxCredentialsBodyBytes = 8 * 1024

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCredentialsBodyBytes)
	mediaT, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaT != "application/json" {
		http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)
		return credentials{}, false
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input credentials

	if err := decoder.Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return credentials{}, false
		}
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return credentials{}, false
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "expected one JSON value", http.StatusBadRequest)
		return credentials{}, false
	}
	return input, true
}
