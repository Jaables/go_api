package middleware

import (
	"errors"
	"net/http"
)

var UnauthorizedError = errors.New("Invalid username or token.")

func authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var username string = r.
	})
}