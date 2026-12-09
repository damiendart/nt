// Copyright (C) Damien Dart, <damiendart@pobox.com>.
// This file is distributed under the MIT licence. For more information,
// please refer to the accompanying "LICENCE" file.

package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

var (
	// ErrBadRequest indicates that the request was not processed due to
	// something the server considered to be a client error.
	ErrBadRequest = errors.New("bad request")

	// ErrNotFound indicates that the requested resource could not be found.
	ErrNotFound = errors.New("not found")
)

// Responder provides helpers to write HTTP responses.
type Responder struct{}

// Error responds with a text error message.
func (with *Responder) Error(format string, args ...any) ChainableHandler {
	err := fmt.Errorf(format, args...)

	return func(w http.ResponseWriter, r *http.Request) ChainableHandler {
		switch {
		case errors.Is(err, ErrBadRequest):
			return with.Text("400 Bad Request", http.StatusBadRequest)
		case errors.Is(err, ErrNotFound):
			return with.Text("404 Not Found", http.StatusNotFound)
		}

		addAccessLogAttrs(r.Context(), slog.String("error", err.Error()))

		return with.Text("500 Internal Server Error", http.StatusInternalServerError)
	}
}

// HTML writes an HTML response with the status code.
func (with *Responder) HTML(src io.WriterTo, code int) ChainableHandler {
	return func(w http.ResponseWriter, r *http.Request) ChainableHandler {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(code)
		_, _ = src.WriteTo(w)

		return nil
	}
}

// Redirect redirects the request to the given URL with the status code.
func (with *Responder) Redirect(url string, code int) ChainableHandler {
	return func(w http.ResponseWriter, r *http.Request) ChainableHandler {
		http.Redirect(w, r, url, code)

		return nil
	}
}

// Text writes a text response with the status code.
func (with *Responder) Text(message string, code int) ChainableHandler {
	return func(w http.ResponseWriter, r *http.Request) ChainableHandler {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(code)
		_, _ = fmt.Fprintf(w, "%s", message)

		return nil
	}
}
