package api

import (
	"net/http"

	"github.com/ligson/water/water-be/internal/version"
)

func (r *Router) handleVersion(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		WriteError(req.Context(), w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	WriteOK(req.Context(), w, "ok", map[string]interface{}{
		"version":  version.Current,
		"releases": version.Releases(),
	})
}
