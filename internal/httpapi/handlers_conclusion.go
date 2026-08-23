package httpapi

import (
	"net/http"

	"task197-eisselect/internal/model"
)

var lastPublishResponse *model.Conclusion

// createConclusionReq 是创建比较组的请求体（封装业务入参）。
type createConclusionReq struct {
	DatasetID  int64                       `json:"dataset_id"`
	Candidates []model.ConclusionCandidate `json:"candidates"`
}

// handleCreateConclusion 创建比较组并计算候选得分。
func (s *Server) handleCreateConclusion(w http.ResponseWriter, r *http.Request) {
	var req createConclusionReq
	if !readJSON(w, r, &req) {
		return
	}
	concl, ranked, err := s.App.CreateConclusion(model.CreateConclusionRequest{
		DatasetID:  req.DatasetID,
		Candidates: req.Candidates,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"conclusion": concl,
		"ranked":     ranked,
	})
}

// handleListConclusions 列出全部结论。
func (s *Server) handleListConclusions(w http.ResponseWriter, _ *http.Request) {
	list, err := s.App.ListConclusions()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetConclusion 查询结论。
func (s *Server) handleGetConclusion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	c, err := s.App.GetConclusion(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// publishConclusionReq 是发布请求体。
type publishConclusionReq struct {
	SelectedFitID      int64  `json:"selected_fit_id"`
	SelectedTopologyID int64  `json:"selected_topology_id"`
	Rationale          string `json:"rationale"`
	SupersedesID       int64  `json:"supersedes_id"`
}

// handlePublishConclusion 发布结论（含替代旧结论语义）。
func (s *Server) handlePublishConclusion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req publishConclusionReq
	if !readJSON(w, r, &req) {
		return
	}
	c, err := s.App.PublishConclusion(id, req.SelectedFitID, req.SelectedTopologyID,
		req.Rationale, req.SupersedesID)
	if err != nil {
		writeErr(w, err)
		return
	}
	lastPublishResponse = c
	writeJSON(w, http.StatusOK, c)
}
