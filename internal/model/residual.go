package model

import "time"

// ResidualKind 描述残差结构诊断的结论类别。
type ResidualKind string

const (
	ResidualRandom      ResidualKind = "random"       // 残差近似随机分布，模型解释充分
	ResidualSystematic  ResidualKind = "systematic"   // 残差存在系统偏差，模型在某频段失配
	ResidualInconclusive ResidualKind = "inconclusive" // 样本不足或无法判定
)

// ResidualAnalysis 是一次拟合完成后对残差结构做诊断的结果。
// 诊断按对数频段分组，比较各频段加权残差均值与整体标准误，
// 输出系统性偏差最显著的频段，供工程师决定是否屏蔽后重跑。
type ResidualAnalysis struct {
	ID            int64        `json:"id"`
	TaskID        int64        `json:"task_id"`
	DatasetID     int64        `json:"dataset_id"`
	TopologyID    int64        `json:"topology_id"`
	Kind          ResidualKind `json:"kind"`
	ChiSquared    float64      `json:"chi_squared"`
	ReducedChi2   float64      `json:"reduced_chi2"`
	WeightedRMS   float64      `json:"weighted_rms"`
	RSquared      float64      `json:"r_squared"`
	DegreesOfFreedom int       `json:"degrees_of_freedom"`
	WorstBandLo   float64      `json:"worst_band_lo_hz"`
	WorstBandHi   float64      `json:"worst_band_hi_hz"`
	WorstBandBias float64      `json:"worst_band_bias"`
	Summary       string       `json:"summary"`
	CreatedAt     time.Time    `json:"created_at"`
}

// ResidualPoint 是单个频率点的残差分量，供查询接口展示。
type ResidualPoint struct {
	FrequencyHz float64 `json:"frequency_hz"`
	Real        float64 `json:"real_ohm"`
	Imag        float64 `json:"imag_ohm"`
	Masked      bool    `json:"masked"`
}

// ResidualReport 聚合残差点与整体统计。
type ResidualReport struct {
	Analysis  ResidualAnalysis `json:"analysis"`
	Points    []ResidualPoint  `json:"points"`
	BandCount int              `json:"band_count"`
}
