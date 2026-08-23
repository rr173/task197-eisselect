// Package model 定义电池电化学阻抗等效模型选择服务的领域实体、
// 状态常量、请求响应结构与稳定错误码。
package model

import "time"

// DatasetStatus 描述电芯阻抗数据集的流转状态。
//
// 状态机：uploaded(待上传完成) → ready(可拟合) → archived(已归档)
// 数据集只有在 ready 状态才能被拟合任务引用；归档后禁止追加谱点，
// 只保留查询能力。
type DatasetStatus string

const (
	DatasetUploaded DatasetStatus = "uploaded"
	DatasetReady    DatasetStatus = "ready"
	DatasetArchived DatasetStatus = "archived"
)

// Dataset 是一次电化学阻抗谱测量批次的载体。它绑定一组复阻抗点，
// 记录测量条件（温度、SOC）与内容哈希，哈希用于幂等去重：
// 相同条件下的相同谱点重复上传不会重复拟合。
type Dataset struct {
	ID          int64         `json:"id"`
	Name        string        `json:"name"`
	Temperature float64       `json:"temperature_c"`
	SoC         float64       `json:"soc_pct"`
	Status      DatasetStatus `json:"status"`
	Hash        string        `json:"hash"`
	PointCount  int           `json:"point_count"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// CreateDatasetRequest 是创建数据集的入参。Points 必须按频率升序，
// 频率必须严格递增，且每个点必须携带完整实部与虚部。
type CreateDatasetRequest struct {
	Name        string  `json:"name"`
	Temperature float64 `json:"temperature_c"`
	SoC         float64 `json:"soc_pct"`
	Points      []Point `json:"points"`
}

// Point 是单个频率下的复阻抗观测。
type Point struct {
	FrequencyHz float64 `json:"frequency_hz"`
	Real        float64 `json:"real_ohm"`
	Imag        float64 `json:"imag_ohm"`
}
