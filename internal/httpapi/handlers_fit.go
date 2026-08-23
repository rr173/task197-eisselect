package httpapi

import (
	"net/http"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
)

// handleCreateFit 创建拟合任务。
func (s *Server) handleCreateFit(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFitRequest
	if !readJSON(w, r, &req) {
		return
	}
	task, err := s.App.CreateFit(req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// handleListFits 列出拟合任务。
func (s *Server) handleListFits(w http.ResponseWriter, _ *http.Request) {
	list, err := s.App.Store.ListFitTasks()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetFit 查询拟合任务详情。
func (s *Server) handleGetFit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	task, err := s.App.Store.GetFitTask(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// handleRunFit 执行拟合任务（同步）。
func (s *Server) handleRunFit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	opts := fitting.DefaultOptions()
	if maxIterStr := r.URL.Query().Get("max_iter"); maxIterStr != "" {
		var maxIter int
		if err := fmtSscan(maxIterStr, &maxIter); err != nil || maxIter <= 0 {
			writeErr(w, model.NewError(model.ErrInvalidInput, "max_iter 参数非法"))
			return
		}
		opts.MaxIter = maxIter
	}
	task, err := s.App.RunFit(id, opts)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// handleCancelFit 取消排队任务。
func (s *Server) handleCancelFit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	task, err := s.App.CancelFit(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// handleGetFitIterations 查询任务迭代快照。
func (s *Server) handleGetFitIterations(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	its, err := s.App.GetFitIterations(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, its)
}

// fmtSscan 解析单个整数（避免 strconv 依赖的简单实现）。
func fmtSscan(s string, out *int) error {
	if s == "" {
		return model.NewError(model.ErrInvalidInput, "空值")
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return model.Errorf(model.ErrInvalidInput, "非法数值 %q", s)
		}
		n = n*10 + int(c-'0')
	}
	*out = n
	return nil
}
