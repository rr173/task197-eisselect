package httpapi

import (
	"net/http"

	"task197-eisselect/internal/model"
)

// handleAnalyzeResidual 对收敛任务执行残差诊断并持久化。
func (s *Server) handleAnalyzeResidual(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	analysis, err := s.App.AnalyzeResidual(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, analysis)
}

// handleListResiduals 列出任务的残差诊断历史。
func (s *Server) handleListResiduals(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	list, err := s.App.ListResiduals(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetResidual 按 ID 查询残差诊断。
func (s *Server) handleGetResidual(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	analysis, err := s.App.GetResidual(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, analysis)
}

// handleCreateMask 登记频段屏蔽。
func (s *Server) handleCreateMask(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMaskRequest
	if !readJSON(w, r, &req) {
		return
	}
	mask, err := s.App.CreateMask(req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, mask)
}

// handleListMasks 查询数据集的激活屏蔽。
func (s *Server) handleListMasks(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	masks, err := s.App.ListMasks(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, masks)
}

// handleMaskImpact 统计屏蔽影响的谱点。
func (s *Server) handleMaskImpact(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	stats, err := s.App.MaskImpact(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// handleRemoveMask 移除屏蔽（软删除）。
func (s *Server) handleRemoveMask(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	mask, err := s.App.RemoveMask(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mask)
}
