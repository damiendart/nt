// Copyright (C) Damien Dart, <damiendart@pobox.com>.
// This file is distributed under the MIT licence. For more information,
// please refer to the accompanying "LICENCE" file.

package server

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/damiendart/nt/internal/markdown"
)

// ChainableHandler is a chainable [http.Handler] implementation.
type ChainableHandler func(response http.ResponseWriter, r *http.Request) ChainableHandler

// ServeHTTP makes [ChainableHandler] implement the [http.Handler]
// interface and continues running the chain until nil is returned.
func (ch ChainableHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if next := ch(w, r); next != nil {
		next.ServeHTTP(w, r)
	}
}

// NewNotesShowHandler returns a handler for showing rendered notes.
func NewNotesShowHandler(markdown markdown.Service, with Responder, root *os.Root) ChainableHandler {
	return func(w http.ResponseWriter, r *http.Request) ChainableHandler {
		if strings.HasSuffix(r.PathValue("name"), ".md") {
			u := r.URL.Clone()
			u.Path = strings.TrimSuffix(u.Path, ".md")

			return with.Redirect(u.String(), http.StatusMovedPermanently)
		}

		md, err := root.Open(r.PathValue("name") + ".md")
		if err != nil {
			if pathError, ok := errors.AsType[*os.PathError](err); ok {
				if errors.Is(pathError.Err, os.ErrNotExist) ||
					// See <https://github.com/golang/go/issues/74640>.
					strings.Contains(err.Error(), "path escapes from parent") {
					return with.Error("%w", ErrNotFound)
				}
			}

			return with.Error("unable to open file: %w", err)
		}
		defer md.Close()

		content, err := io.ReadAll(md)
		if err != nil {
			return with.Error("unable to read file: %w", err)
		}

		var buf bytes.Buffer
		if err := markdown.Render(&buf, content); err != nil {
			return with.Error("unable to render markdown: %w", err)
		}

		return with.HTML(&buf, http.StatusOK)
	}
}
