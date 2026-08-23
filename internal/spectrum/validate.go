// Package spectrum 负责电芯阻抗谱点的校验、内容哈希与频段划分。
// 它是数据集进入拟合流程前的第一道关卡：频率必须严格递增、
// 每个点必须同时具备实部与虚部、虚部不能缺失为 NaN。
package spectrum

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"

	"task197-eisselect/internal/model"
)

// MinFreq / MaxFreq 定义可接受的物理频率范围（Hz）。
const (
	MinFreq = 1e-6
	MaxFreq = 1e12
)

// ValidatePoints 校验一组谱点。任一违规立即返回带错误码的 AppError：
//   - 频率非严格递增 → ErrFreqNotMonotonic
//   - 频率越界 / 非有限值 → ErrInvalidInput
//   - 实部或虚部缺失（NaN / Inf）→ ErrImagMissing
//
// 校验通过后返回按频率升序的稳定副本。
func ValidatePoints(pts []model.Point) ([]model.Point, error) {
	if len(pts) == 0 {
		return nil, model.NewError(model.ErrInvalidInput, "谱点列表为空")
	}
	out := make([]model.Point, len(pts))
	copy(out, pts)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].FrequencyHz < out[j].FrequencyHz
	})
	for i, p := range out {
		if !isFinite(p.FrequencyHz) || p.FrequencyHz <= MinFreq || p.FrequencyHz > MaxFreq {
			return nil, model.Errorf(model.ErrInvalidInput, "第 %d 点频率 %v 非法", i+1, p.FrequencyHz)
		}
		if !isFinite(p.Real) || !isFinite(p.Imag) {
			return nil, model.Errorf(model.ErrImagMissing, "第 %d 点实部/虚部缺失", i+1)
		}
		if i > 0 && out[i].FrequencyHz <= out[i-1].FrequencyHz {
			return nil, model.Errorf(model.ErrFreqNotMonotonic,
				"频率未严格递增：第 %d 点 %v 不大于第 %d 点 %v",
				i+1, out[i].FrequencyHz, i, out[i-1].FrequencyHz)
		}
	}
	return out, nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// HashPoints 计算谱点内容的 SHA-256。哈希覆盖频率、实部与虚部，
// 用于数据集幂等：同哈希的谱点不会重复拟合。
func HashPoints(pts []model.Point) string {
	h := sha256.New()
	for _, p := range pts {
		fmt.Fprintf(h, "%.9e|%.9e|%.9e\n", p.FrequencyHz, p.Real, p.Imag)
	}
	return hex.EncodeToString(h.Sum(nil))
}
