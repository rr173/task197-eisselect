package model

import "time"

// ConclusionStatus 描述选择结论的生命周期。
//
// 状态机：comparing(待比较) → candidate(候选) → published(已发布) → superseded(已替代)
// 发布是结论的冻结点：已发布结论不可修改，只能被新结论替代，
// 替代记录会保留旧结论的历史引用。
type ConclusionStatus string

const (
	StatusComparing  ConclusionStatus = "comparing"
	StatusCandidate  ConclusionStatus = "candidate"
	StatusPublished  ConclusionStatus = "published"
	StatusSuperseded ConclusionStatus = "superseded"
)

// Conclusion 记录一次模型选择结论：在给定数据集上比较多个
// 拟合任务，选出解释力最强（残差最优且参数合理）的拓扑。
type Conclusion struct {
	ID            int64            `json:"id"`
	DatasetID     int64            `json:"dataset_id"`
	SelectedFitID int64            `json:"selected_fit_id"`
	SelectedTopologyID int64       `json:"selected_topology_id"`
	Status        ConclusionStatus `json:"status"`
	Rationale     string           `json:"rationale"`
	Version       int              `json:"version"`
	SupersedesID  int64            `json:"supersedes_id"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

// ConclusionCandidate 是结论创建时提交的候选拟合任务清单。
type ConclusionCandidate struct {
	FitID      int64  `json:"fit_id"`
	TopologyID int64  `json:"topology_id"`
	Weight     float64 `json:"weight"`
}

// CreateConclusionRequest 创建比较组。
type CreateConclusionRequest struct {
	DatasetID  int64                 `json:"dataset_id"`
	Candidates []ConclusionCandidate `json:"candidates"`
}

// ConclusionScore 是单个候选的评分明细。
type ConclusionScore struct {
	FitID            int64   `json:"fit_id"`
	TopologyID       int64   `json:"topology_id"`
	TopologyName     string  `json:"topology_name"`
	RSquared         float64 `json:"r_squared"`
	ReducedChi2      float64 `json:"reduced_chi2"`
	WeightedRMS      float64 `json:"weighted_rms"`
	ParamCount       int     `json:"param_count"`
	TotalScore       float64 `json:"total_score"`
}
