package model

import "time"

// FitTaskStatus 描述一次拟合任务的生命周期。
//
// 状态机：
//   queued(排队) → running(运行中) → converged(收敛) | boundary_conflict(边界冲突) | failed(失败)
//
// 收敛任务的迭代快照全部落库；中断的任务在重启后从最后一次迭代
// 恢复（iteration 游标续传语义）。
type FitTaskStatus string

const (
	FitQueued          FitTaskStatus = "queued"
	FitRunning         FitTaskStatus = "running"
	FitConverged       FitTaskStatus = "converged"
	FitBoundaryConflict FitTaskStatus = "boundary_conflict"
	FitFailed          FitTaskStatus = "failed"
)

// FitTask 绑定一个数据集与一个拓扑，保存拟合的总体结果。
// 同一 (dataset_id, topology_id) 只允许存在一个活动任务，
// 重复创建直接返回既有任务（幂等）。
type FitTask struct {
	ID           int64        `json:"id"`
	DatasetID    int64        `json:"dataset_id"`
	TopologyID   int64        `json:"topology_id"`
	Status       FitTaskStatus `json:"status"`
	Iterations   int          `json:"iterations"`
	Objective    float64      `json:"objective"`
	ChiSquared   float64      `json:"chi_squared"`
	ParamsJSON   string       `json:"params_json"`
	ResidualJSON string       `json:"residual_json"`
	Message      string       `json:"message"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// FitIteration 是一次拟合的单步迭代快照，用于中断恢复与诊断审计。
type FitIteration struct {
	ID         int64     `json:"id"`
	TaskID     int64     `json:"task_id"`
	IterNo     int       `json:"iter_no"`
	Objective  float64   `json:"objective"`
	ParamsJSON string    `json:"params_json"`
	StepNorm   float64   `json:"step_norm"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateFitRequest 创建拟合任务。
type CreateFitRequest struct {
	DatasetID  int64 `json:"dataset_id"`
	TopologyID int64 `json:"topology_id"`
	MaxIter    int   `json:"max_iter"`
}

// FitProgress 是运行中的任务摘要。
type FitProgress struct {
	TaskID     int64     `json:"task_id"`
	Status     FitTaskStatus `json:"status"`
	Iterations int       `json:"iterations"`
	Objective  float64   `json:"objective"`
	Message    string    `json:"message"`
}
