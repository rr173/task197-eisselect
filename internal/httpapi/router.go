package httpapi

import (
	"net/http"

	"task197-eisselect/internal/service"
)

// Server 持有 HTTP 层依赖。
type Server struct {
	App *service.App
}

// New 构造 HTTP Server 并注册全部路由。
// 路由前缀统一为 /api。
func New(app *service.App) *Server {
	return &Server{App: app}
}

// Handler 返回根 http.Handler（含路由）。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// ---- 数据集 ----
	mux.HandleFunc("POST /api/datasets", s.handleCreateDataset)
	mux.HandleFunc("GET /api/datasets", s.handleListDatasets)
	mux.HandleFunc("GET /api/datasets/{id}", s.handleGetDataset)
	mux.HandleFunc("GET /api/datasets/{id}/points", s.handleGetDatasetPoints)
	mux.HandleFunc("POST /api/datasets/{id}/archive", s.handleArchiveDataset)
	mux.HandleFunc("GET /api/datasets/{id}/hash", s.handleDatasetHash)

	// ---- 拓扑 ----
	mux.HandleFunc("POST /api/topologies", s.handleCreateTopology)
	mux.HandleFunc("GET /api/topologies", s.handleListTopologies)
	mux.HandleFunc("GET /api/topologies/{id}", s.handleGetTopology)
	mux.HandleFunc("GET /api/topologies/{id}/nodes", s.handleGetTopologyNodes)
	mux.HandleFunc("PUT /api/topologies/{id}", s.handleUpdateTopology)
	mux.HandleFunc("POST /api/topologies/{id}/disable", s.handleDisableTopology)
	mux.HandleFunc("POST /api/topologies/{id}/recover", s.handleRecoverTopology)
	mux.HandleFunc("GET /api/topologies/{id}/impedance", s.handleEvaluateImpedance)

	// ---- 拟合 ----
	mux.HandleFunc("POST /api/fits", s.handleCreateFit)
	mux.HandleFunc("GET /api/fits", s.handleListFits)
	mux.HandleFunc("GET /api/fits/{id}", s.handleGetFit)
	mux.HandleFunc("POST /api/fits/{id}/run", s.handleRunFit)
	mux.HandleFunc("POST /api/fits/{id}/cancel", s.handleCancelFit)
	mux.HandleFunc("GET /api/fits/{id}/iterations", s.handleGetFitIterations)

	// ---- 残差诊断 ----
	mux.HandleFunc("POST /api/fits/{id}/residual", s.handleAnalyzeResidual)
	mux.HandleFunc("GET /api/fits/{id}/residuals", s.handleListResiduals)
	mux.HandleFunc("GET /api/residuals/{id}", s.handleGetResidual)

	// ---- 频段屏蔽 ----
	mux.HandleFunc("POST /api/masks", s.handleCreateMask)
	mux.HandleFunc("GET /api/datasets/{id}/masks", s.handleListMasks)
	mux.HandleFunc("GET /api/datasets/{id}/masks/impact", s.handleMaskImpact)
	mux.HandleFunc("DELETE /api/masks/{id}", s.handleRemoveMask)

	// ---- 结论 ----
	mux.HandleFunc("POST /api/conclusions", s.handleCreateConclusion)
	mux.HandleFunc("GET /api/conclusions", s.handleListConclusions)
	mux.HandleFunc("GET /api/conclusions/{id}", s.handleGetConclusion)
	mux.HandleFunc("POST /api/conclusions/{id}/publish", s.handlePublishConclusion)

	// ---- 元信息 ----
	mux.HandleFunc("GET /api/stats", s.handleStats)
	mux.HandleFunc("GET /api/version", s.handleVersion)
	mux.HandleFunc("GET /api/health", s.handleHealth)

	return logRequests(mux)
}

// logRequests 简单访问日志中间件。
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
