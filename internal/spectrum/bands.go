package spectrum

import (
	"math"

	"task197-eisselect/internal/model"
)

// Band 表示一个半开频段 [Lo, Hi)，用于残差分组诊断。
type Band struct {
	Lo float64
	Hi float64
}

// BandsPerDecade 是残差诊断的默认频段密度：每个数量级 2 段。
const BandsPerDecade = 2

// LogBands 把 [lo, hi] 频率范围按对数均匀切成若干频段。
// 返回按频率升序的频段列表，保证每个频段非空边界。
func LogBands(lo, hi float64, perDecade int) []Band {
	if lo <= 0 || hi <= lo || perDecade <= 0 {
		return []Band{{Lo: lo, Hi: hi}}
	}
	step := 1.0 / float64(perDecade)
	var bands []Band
	cur := math.Log10(lo)
	end := math.Log10(hi)
	for cur < end {
		next := math.Min(cur+step, end)
		bands = append(bands, Band{Lo: math.Pow(10, cur), Hi: math.Pow(10, next)})
		cur = next
	}
	if len(bands) == 0 {
		bands = []Band{{Lo: lo, Hi: hi}}
	}
	return bands
}

// Masked 判断某个频率是否落在任一激活屏蔽内。屏蔽区间是闭区间。
func Masked(freq float64, masks []model.BandMask) bool {
	for _, m := range masks {
		if m.Status != model.BandMaskActive {
			continue
		}
		if freq >= m.FreqLoHz && freq <= m.FreqHiHz {
			return true
		}
	}
	return false
}

// MaskStats 统计数据集谱点中受屏蔽影响的点数。
func MaskStats(points []model.Point, masks []model.BandMask) model.MaskStats {
	var st model.MaskStats
	for _, p := range points {
		if Masked(p.FrequencyHz, masks) {
			st.MaskedPoints++
		} else {
			st.KeptPoints++
		}
	}
	return st
}

// DecadeIndex 计算频率所属的对数十年编号（用于展示与调试）。
func DecadeIndex(freq float64) int {
	if freq <= 0 {
		return 0
	}
	return int(math.Floor(math.Log10(freq)))
}
