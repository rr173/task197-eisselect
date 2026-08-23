package spectrum

import (
	"math"
	"testing"

	"task197-eisselect/internal/model"
)

func TestValidatePoints(t *testing.T) {
	pts := []model.Point{
		{FrequencyHz: 0.1, Real: 100, Imag: -50},
		{FrequencyHz: 1, Real: 120, Imag: -80},
		{FrequencyHz: 10, Real: 200, Imag: -40},
	}
	got, err := ValidatePoints(pts)
	if err != nil {
		t.Fatalf("ValidatePoints 失败: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("点数不匹配: %d", len(got))
	}
}

func TestValidatePointsRejectsNonMonotonic(t *testing.T) {
	pts := []model.Point{
		{FrequencyHz: 1, Real: 100, Imag: -50},
		{FrequencyHz: 1, Real: 120, Imag: -80}, // 频率重复
	}
	_, err := ValidatePoints(pts)
	if err == nil {
		t.Fatal("期望频率重复被拒绝")
	}
	if err.Error() != "FREQ_NOT_MONOTONIC" && !contains(err.Error(), "FREQ_NOT_MONOTONIC") {
		t.Fatalf("错误码不对: %v", err)
	}
}

func TestValidatePointsRejectsMissingImag(t *testing.T) {
	pts := []model.Point{
		{FrequencyHz: 1, Real: 100, Imag: 0},
		{FrequencyHz: 2, Real: 120, Imag: 0}, // 虚部缺失（为 0 不算缺失，NaN 才算）
	}
	pts[1].Imag = nan()
	_, err := ValidatePoints(pts)
	if err == nil {
		t.Fatal("期望 NaN 虚部被拒绝")
	}
	if !contains(err.Error(), "IMAG_MISSING") {
		t.Fatalf("错误码不对: %v", err)
	}
}

func TestHashPointsDeterministic(t *testing.T) {
	pts1, err := ValidatePoints([]model.Point{{FrequencyHz: 1, Real: 1, Imag: 2}, {FrequencyHz: 2, Real: 3, Imag: 4}})
	if err != nil {
		t.Fatal(err)
	}
	pts2, err := ValidatePoints([]model.Point{{FrequencyHz: 2, Real: 3, Imag: 4}, {FrequencyHz: 1, Real: 1, Imag: 2}})
	if err != nil {
		t.Fatal(err)
	}
	if HashPoints(pts1) != HashPoints(pts2) {
		t.Fatal("哈希应不依赖上传顺序（ValidatePoints 会排序）")
	}
}

func TestMasked(t *testing.T) {
	masks := []model.BandMask{
		{ID: 1, DatasetID: 1, FreqLoHz: 10, FreqHiHz: 100, Status: model.BandMaskActive},
	}
	if !Masked(50, masks) {
		t.Fatal("50Hz 应在屏蔽内")
	}
	if Masked(200, masks) {
		t.Fatal("200Hz 不应在屏蔽内")
	}
	masks[0].Status = model.BandMaskRemoved
	if Masked(50, masks) {
		t.Fatal("已移除的屏蔽不应生效")
	}
}

func nan() float64 {
	return math.NaN()
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
