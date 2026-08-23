// Package fitting 实现带边界的复数最小二乘拟合。
//
// 目标函数：对每个（未屏蔽）谱点计算模型与实测的复数残差，
// 按实测模长加权归一，目标为残差平方和。优化算法采用带箱约束
// 的 Levenberg-Marquardt（参数钳制到边界，步长受限时判定边界冲突）。
package fitting

import (
	"math"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
	"task197-eisselect/internal/topology"
)

// DataPoint 是参与拟合的一个观测点及其屏蔽标记。
type DataPoint struct {
	Freq   float64
	Real   float64
	Imag   float64
	Masked bool
}

// Objective 封装拟合目标函数与观测数据。
type Objective struct {
	Compiled *topology.Compiled
	Points   []DataPoint
}

// BuildDataPoints 从谱点与屏蔽集合构造拟合数据点。
// 被屏蔽的点不参与残差计算，但保留在列表中以便展示。
func BuildDataPoints(points []model.Point, masks []model.BandMask) []DataPoint {
	out := make([]DataPoint, 0, len(points))
	for _, p := range points {
		out = append(out, DataPoint{
			Freq:   p.FrequencyHz,
			Real:   p.Real,
			Imag:   p.Imag,
			Masked: spectrum.Masked(p.FrequencyHz, masks),
		})
	}
	return out
}

// ActiveCount 返回未屏蔽的数据点数量。
func (o *Objective) ActiveCount() int {
	n := 0
	for _, p := range o.Points {
		if !p.Masked {
			n++
		}
	}
	return n
}

// Residuals 计算加权残差向量。每个未屏蔽点贡献两个分量：
//
//	r = [ (Re_m - Re_d)/|Z_d| , (Im_m - Im_d)/|Z_d| ]
//
// 权重为实测模长的倒数，避免高频低阻抗点被低频大阻抗点淹没。
// x 会被钳制到参数边界后参与计算。
func (o *Objective) Residuals(x []float64) []float64 {
	x = o.Compiled.Project(x)
	var r []float64
	for _, p := range o.Points {
		if p.Masked {
			continue
		}
		z := o.Compiled.Evaluate(p.Freq, x)
		scale := 1.0
		if mag := math.Hypot(p.Real, p.Imag); mag > 1e-12 {
			scale = 1 / mag
		}
		r = append(r, (z.Re-p.Real)*scale, (z.Im-p.Imag)*scale)
	}
	return r
}

// Value 返回目标函数值 Σr²。
func (o *Objective) Value(x []float64) float64 {
	r := o.Residuals(x)
	s := 0.0
	for _, v := range r {
		s += v * v
	}
	return s
}

// Gradient 返回数值梯度（中心差分）。
func (o *Objective) Gradient(x []float64, h float64) []float64 {
	g := make([]float64, len(x))
	for i := range x {
		if o.Compiled.Fixed[i] {
			continue
		}
		xp := clone(x)
		xp[i] += h
		xm := clone(x)
		xm[i] -= h
		g[i] = (o.Value(xp) - o.Value(xm)) / (2 * h)
	}
	return g
}

func clone(x []float64) []float64 {
	out := make([]float64, len(x))
	copy(out, x)
	return out
}
