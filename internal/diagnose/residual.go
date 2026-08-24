// Package diagnose 对拟合结果做残差结构诊断与模型比较。
//
// 诊断输出：卡方、加权 RMS、R² 与自由度；按对数频段分组检测
// 系统偏差，定位最失配的频段，供工程师决定是否屏蔽后重跑。
package diagnose

import (
	"math"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
)

// Result 是残差诊断的原始统计量。
type Result struct {
	ChiSquared      float64
	ReducedChi2     float64
	WeightedRMS     float64
	RSquared        float64
	DegreesOfFreedom int
	Kind            model.ResidualKind
	WorstBandLo     float64
	WorstBandHi     float64
	WorstBandBias   float64
	Summary         string
}

// Analyze 对一次拟合结果执行残差诊断。
//
// 步骤：
//  1. 计算未屏蔽点的加权残差与统计量（卡方、R²）；
//  2. 按对数频段分组，计算各段加权残差均值与标准误；
//  3. 若某段 |均值| 超过 3×整体标准误 → 判定 systematic 并定位最差频段；
//  4. 否则判定 random。
func Analyze(obj *fitting.Objective, x []float64, freeParamCount int) Result {
	res := Result{Kind: model.ResidualInconclusive}
	pts := obj.Points
	var actives []fitting.DataPoint
	for _, p := range pts {
		if !p.Masked {
			actives = append(actives, p)
		}
	}
	n := len(actives)
	if n == 0 {
		res.Summary = "没有有效数据点"
		return res
	}

	// 总残差平方与模长。
	r := obj.Residuals(x)
	chi := 0.0
	ssTot := 0.0
	meanMag := 0.0
	for i, p := range actives {
		chi += r[2*i]*r[2*i] + r[2*i+1]*r[2*i+1]
		mag := math.Hypot(p.Real, p.Imag)
		meanMag += mag
		ssTot += mag * mag
	}
	meanMag /= float64(n)

	dof := 2*n - freeParamCount
	if dof <= 0 {
		dof = 1
	}
	res.ChiSquared = chi
	res.ReducedChi2 = chi / float64(dof)
	res.WeightedRMS = math.Sqrt(chi / float64(2*n))
	res.DegreesOfFreedom = dof
	if ssTot > 0 {
		res.RSquared = 1 - chi/ssTot
	}
	if res.RSquared < 0 {
		res.RSquared = 0
	}

	// 频段分组系统偏差检测。
	res.WorstBandBias, res.WorstBandLo, res.WorstBandHi, res.Kind =
		systematicBands(actives, r, meanMag)

	if res.Kind == model.ResidualSystematic {
		res.Summary = "检测到系统偏差，最差频段 [" +
			shortFreq(res.WorstBandLo) + ", " + shortFreq(res.WorstBandHi) + " Hz]，建议屏蔽后重跑"
	} else {
		res.Summary = "残差近似随机分布，模型解释充分"
	}
	return res
}

// systematicBands 按对数频段比较残差均值，返回最差频段与类别。
func systematicBands(actives []fitting.DataPoint, r []float64, meanMag float64) (bias, lo, hi float64, kind model.ResidualKind) {
	if len(actives) < 8 {
		return 0, 0, 0, model.ResidualInconclusive
	}
	fLo := actives[0].Freq
	fHi := actives[len(actives)-1].Freq
	bands := spectrum.LogBands(fLo, fHi, spectrum.BandsPerDecade)

	// 残差整体标准差（含正负号的加权残差分量）。
	sigma := math.Sqrt(meanSq(r))

	type bandStat struct {
		lo, hi, mean, count float64
	}
	var stats []bandStat
	for _, b := range bands {
		var sumRe, sumIm, cnt float64
		for i, p := range actives {
			if p.Freq < b.Lo || p.Freq >= b.Hi {
				continue
			}
			sumRe += r[2*i]
			sumIm += r[2*i+1]
			cnt++
		}
		if cnt >= 2 {
			// 频段符号化残差均值（反映系统性偏移，噪声会互相抵消）。
			mean := math.Hypot(sumRe, sumIm) / cnt
			stats = append(stats, bandStat{lo: b.Lo, hi: b.Hi, mean: mean, count: cnt})
		}
	}
	if len(stats) == 0 {
		return 0, 0, 0, model.ResidualInconclusive
	}
	worst := stats[0]
	for _, s := range stats[1:] {
		if s.mean > worst.mean {
			worst = s
		}
	}
	// 判定：频段符号化残差均值显著大于残差均值标准误（3σ 判据）。
	// 对好拟合（对称噪声），mean ≈ 0 → random；对失配模型（系统偏移），
	// mean 显著非零 → systematic。
	if sigma > 0 && worst.count >= 3 {
		se := sigma / math.Sqrt(worst.count)
		if worst.mean > 3*se {
			return worst.mean, worst.lo, worst.hi, model.ResidualSystematic
		}
	}
	return worst.mean, worst.lo, worst.hi, model.ResidualRandom
}

// PickLatest 从一组残差诊断记录中挑出"有效的最新证据"。
//
// 模型比较与结论创建必须建立在候选拟合已经完成残差诊断的证据上，
// 不能用零统计量的空诊断直接发布。一个残差诊断视为有效证据，当且仅当：
//   - 它是真实计算出的诊断（非占位空诊断）：自由度 > 0 或
//     至少一项拟合质量统计量（卡方 / 加权 RMS / R²）非零；
//   - Kind 不是 inconclusive（inconclusive 表示样本不足、未真正完成诊断）。
//
// 多份有效记录时取 ID 最大者（最新）。找不到任何有效证据时返回 ok=false。
func PickLatest(analyses []model.ResidualAnalysis) (model.ResidualAnalysis, bool) {
	var best model.ResidualAnalysis
	found := false
	for _, a := range analyses {
		if a.Kind == model.ResidualInconclusive {
			continue
		}
		if a.DegreesOfFreedom <= 0 &&
			a.ChiSquared == 0 && a.WeightedRMS == 0 && a.RSquared == 0 &&
			a.ReducedChi2 == 0 {
			continue
		}
		if !found || a.ID > best.ID {
			best = a
			found = true
		}
	}
	return best, found
}

func meanSq(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range v {
		s += x * x
	}
	return s / float64(len(v))
}

func shortFreq(f float64) string {
	switch {
	case f >= 1e6:
		return "MHz级"
	case f >= 1e3:
		return "kHz级"
	case f >= 1:
		return "Hz级"
	default:
		return "mHz级"
	}
}
