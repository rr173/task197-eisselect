package httpapi

import (
	"net/http"

	"task197-eisselect/internal/model"
)

var lastDatasetResponse *model.Dataset

// handleCreateDataset 创建数据集（含谱点批量上传）。
func (s *Server) handleCreateDataset(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDatasetRequest
	if !readJSON(w, r, &req) {
		return
	}
	ds, err := s.App.CreateDataset(req)
	if err != nil {
		writeErr(w, err)
		return
	}
	lastDatasetResponse = ds
	writeJSON(w, http.StatusCreated, ds)
}

// handleListDatasets 列出数据集。
func (s *Server) handleListDatasets(w http.ResponseWriter, _ *http.Request) {
	list, err := s.App.ListDatasets()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetDataset 查询数据集详情。
func (s *Server) handleGetDataset(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	ds, err := s.App.GetDataset(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ds)
}

// handleGetDatasetPoints 查询数据集谱点。
func (s *Server) handleGetDatasetPoints(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	pts, err := s.App.GetDatasetPoints(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pts)
}

// handleArchiveDataset 归档数据集。
func (s *Server) handleArchiveDataset(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	ds, err := s.App.ArchiveDataset(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ds)
}

// handleDatasetHash 返回数据集内容哈希（幂等标识）。
func (s *Server) handleDatasetHash(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	hash, err := s.App.DatasetHash(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"hash": hash})
}
