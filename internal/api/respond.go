package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/SAMPATHKUMAR12/minicloud-api/internal/server"
)

const maxBodyBytes = 1 << 20 // 1 MB

// decodeJSON reads a JSON request body into dst.
// It limits the body size and rejects unknown fields.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}

// writeJSON sends v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// writeError sends an error in the same JSON shape every time.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeStoreError maps domain errors from the store to HTTP status codes.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, server.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, server.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("unexpected store error: %v", err) // full detail in our logs
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
