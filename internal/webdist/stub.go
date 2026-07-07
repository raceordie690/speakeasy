//go:build !embedweb

package webdist

import "net/http"

// Handler is nil without the embedweb build tag (API-only dev/test builds;
// the Vite dev server serves the frontend and proxies /api here).
func Handler() http.Handler { return nil }
