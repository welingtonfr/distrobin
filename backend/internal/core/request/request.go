// Package request lê o corpo das requisições HTTP.
package request

import (
	"encoding/json"
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

// Decode lê o JSON do corpo; em caso de erro já responde 400 e devolve false.
func Decode[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var body T
	// shortcut: limite fixo de 64 KB, virar parâmetro quando um módulo precisar de mais
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		failure.Write(w, http.StatusBadRequest, failure.InvalidJSON)
		return body, false
	}
	return body, true
}
