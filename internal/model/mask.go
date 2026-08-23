package model

import "time"

// BandMaskStatus 描述频段屏蔽的生效状态。
type BandMaskStatus string

const (
	BandMaskActive  BandMaskStatus = "active"
	BandMaskRemoved BandMaskStatus = "removed"
)

// BandMask 屏蔽数据集中的一个频段范围。被屏蔽的频率点在后续
// 拟合与残差诊断中不再参与权重计算。屏蔽是证据可追溯的：
// 记录创建者理由，且不删除原始谱点。
type BandMask struct {
	ID         int64         `json:"id"`
	DatasetID  int64         `json:"dataset_id"`
	FreqLoHz   float64       `json:"freq_lo_hz"`
	FreqHiHz   float64       `json:"freq_hi_hz"`
	Reason     string        `json:"reason"`
	Status     BandMaskStatus `json:"status"`
	CreatedAt  time.Time     `json:"created_at"`
}

// CreateMaskRequest 登记一个屏蔽。
type CreateMaskRequest struct {
	DatasetID int64  `json:"dataset_id"`
	FreqLoHz  float64 `json:"freq_lo_hz"`
	FreqHiHz  float64 `json:"freq_hi_hz"`
	Reason    string `json:"reason"`
}

// MaskStats 统计屏蔽对数据集谱点的影响。
type MaskStats struct {
	MaskedPoints int `json:"masked_points"`
	KeptPoints   int `json:"kept_points"`
}
