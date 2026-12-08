//go:build !netrix_ui

// Package webui exposes the compiled Vue frontend when built with netrix_ui.
package webui

import "net/http"

// Register does not serve a placeholder in backend-only development builds.
func Register(_ *http.ServeMux) {}
