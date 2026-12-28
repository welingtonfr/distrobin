package request

import (
	"encoding/json"
	"net/http"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

func Decode[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var body T
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		failure.Write(w, r, failure.InvalidJSON)
		return body, false
	}
	return body, true
}

func ID(w http.ResponseWriter, r *http.Request, unknown error) (uuid.UUID, bool) {
	parsed, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		failure.Write(w, r, unknown)
		return parsed, false
	}
	return parsed, true
}
