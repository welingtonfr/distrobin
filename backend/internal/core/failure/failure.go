package failure

import (
	"errors"
	"log"
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/response"
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *Error) Error() string {
	return e.Message
}

func New(code, message string, status int) *Error {
	return &Error{Code: code, Message: message, Status: status}
}

var (
	Internal        = New("internal_error", "internal error", http.StatusInternalServerError)
	InvalidJSON     = New("invalid_json", "invalid JSON", http.StatusBadRequest)
	Unauthenticated = New("unauthenticated", "not authenticated", http.StatusUnauthorized)
	Forbidden       = New("forbidden", "permission denied", http.StatusForbidden)
)

func Write(w http.ResponseWriter, r *http.Request, err error) {
	var known *Error
	if !errors.As(err, &known) {
		log.Printf("%s: %v", r.Pattern, err)
		known = Internal
	}
	response.JSON(w, known.Status, known)
}
