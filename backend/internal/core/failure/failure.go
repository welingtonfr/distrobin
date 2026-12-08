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
}

func (e *Error) Error() string {
	return e.Message
}

func New(code, message string) *Error {
	return &Error{Code: code, Message: message}
}

var (
	Internal        = New("internal_error", "internal error")
	InvalidJSON     = New("invalid_json", "invalid JSON")
	Unauthenticated = New("unauthenticated", "not authenticated")
	Forbidden       = New("forbidden", "permission denied")
)

func Write(w http.ResponseWriter, status int, err error) {
	var known *Error
	if !errors.As(err, &known) {
		log.Printf("error without code: %v", err)
		status, known = http.StatusInternalServerError, Internal
	}
	response.JSON(w, status, known)
}
