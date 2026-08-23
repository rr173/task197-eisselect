package httpapi

import (
	"net/http"

	"task197-eisselect/internal/model"
)

// handleStats 返回系统统计。
func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	st, err := s.App.Store.Stats()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleVersion 返回版本信息。
func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, model.VersionInfo{
		Service:    "task197-eisselect",
		GoVersion:  "go1.26.3",
		SQLiteVer:  "3.46.1",
		APIVersion: "v1",
	})
}

// handleHealth 健康检查。
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"service": "task197-eisselect",
	})
}
