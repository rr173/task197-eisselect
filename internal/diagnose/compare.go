package diagnose

import (
	"task197-eisselect/internal/model"
)

// ScoreParams 是模型比较评分所需的候选信息。
type ScoreParams struct {
	FitID         int64
	TopologyID    int64
	TopologyName  string
	RSquared      float64
	ReducedChi2   float64
	WeightedRMS   float64
	ParamCount    int
}

// CompareScores 对候选拟合任务按综合得分排序。
//
// 评分规则：R² 占比 60%，加权 RMS 占比 40%（RMS 越小越好）。
// 惩罚项：参数过多（过拟合）的模型按 AIC 风格小幅扣分。
// 返回按得分降序排列的候选列表；得分相同则参数更少者优先。
func CompareScores(cands []ScoreParams) []model.ConclusionScore {
	out := make([]model.ConclusionScore, 0, len(cands))
	for _, c := range cands {
		score := 0.6*c.RSquared + 0.4*max01(1-c.WeightedRMS*10)
		// AIC 惩罚：每多一个自由参数扣 0.01。
		score -= 0.01 * float64(c.ParamCount)
		if score < 0 {
			score = 0
		}
		out = append(out, model.ConclusionScore{
			FitID:       c.FitID,
			TopologyID:  c.TopologyID,
			TopologyName: c.TopologyName,
			RSquared:    c.RSquared,
			ReducedChi2: c.ReducedChi2,
			WeightedRMS: c.WeightedRMS,
			ParamCount:  c.ParamCount,
			TotalScore:  score,
		})
	}
	// 稳定排序：得分降序，参数升序。
	for i := 1; i < len(out); i++ {
		for j := i; j > 0; j-- {
			a, b := out[j-1], out[j]
			if a.TotalScore < b.TotalScore ||
				(a.TotalScore == b.TotalScore && a.ParamCount > b.ParamCount) {
				out[j-1], out[j] = out[j], out[j-1]
			} else {
				break
			}
		}
	}
	return out
}

// max01 把数值夹到 [0,1]。
func max01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
