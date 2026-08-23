package fitting

import (
	"math"
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

// synthRQ 构造 R-(R||Q) 拓扑（与合成谱真值同构）。
func synthRQ() *topology.Compiled {
	p := ReferenceSynth()
	top := &model.Topology{ID: 1, Name: "R-RQ"}
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: topology.ParamR, Initial: p.Rs * 1.5, Lo: 1, Hi: 1000}}},
		{Order: 1, Kind: model.ElementParallel, Parallel: []model.CircuitElement{
			{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
				{Name: topology.ParamR, Initial: p.Rct * 0.5, Lo: 10, Hi: 2000}}},
			{Order: 1, Kind: model.ElementCPE, Params: []model.ElementParam{
				{Name: topology.ParamY0, Initial: p.CPEY0 * 2, Lo: 1e-6, Hi: 1},
				{Name: topology.ParamN, Initial: 0.5, Lo: 0.1, Hi: 1.0}}},
		}},
	}
	c, err := topology.Compile(top, nodes)
	if err != nil {
		panic(err)
	}
	return c
}

func TestSolveConvergesOnSynthData(t *testing.T) {
	pts := SynthesizeSpectrum(ReferenceSynth(), DefaultSpectrumLo, DefaultSpectrumHi,
		DefaultPerDecade, 0.01, 7)
	c := synthRQ()
	obj := &Objective{Compiled: c, Points: BuildDataPoints(pts, nil)}
	res := Solve(obj, c, c.Initial, DefaultOptions())
	if !res.Converged {
		t.Fatalf("期望收敛，实际 boundary=%v msg=%s", res.BoundaryHit, res.Message)
	}
	// 拟合参数应接近真值（±15%）。
	p := ReferenceSynth()
	if math.Abs(res.Params[0]-p.Rs)/p.Rs > 0.15 {
		t.Fatalf("Rs 拟合偏差过大: %v", res.Params[0])
	}
}

func TestSolveBoundaryConflict(t *testing.T) {
	// 用 C 元件拓扑拟合 CPE 数据 → 参数被推边界 → 边界冲突或大残差收敛。
	pts := SynthesizeSpectrum(ReferenceSynth(), DefaultSpectrumLo, DefaultSpectrumHi,
		DefaultPerDecade, 0.01, 7)
	top := &model.Topology{ID: 2, Name: "R-RC"}
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: topology.ParamR, Initial: 50, Lo: 1, Hi: 500}}},
		{Order: 1, Kind: model.ElementParallel, Parallel: []model.CircuitElement{
			{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
				{Name: topology.ParamR, Initial: 200, Lo: 10, Hi: 2000}}},
			{Order: 1, Kind: model.ElementCapacitor, Params: []model.ElementParam{
				{Name: topology.ParamC, Initial: 1e-4, Lo: 1e-6, Hi: 1e-1}}},
		}},
	}
	c, err := topology.Compile(top, nodes)
	if err != nil {
		t.Fatal(err)
	}
	obj := &Objective{Compiled: c, Points: BuildDataPoints(pts, nil)}
	res := Solve(obj, c, c.Initial, DefaultOptions())
	// 失配模型允许 boundary_conflict 或 converged（大残差），但不得 panic/NaN。
	if math.IsNaN(res.Objective) {
		t.Fatal("目标函数为 NaN")
	}
	_ = res
}

func TestObjectiveResidualsMaskedPoints(t *testing.T) {
	pts := SynthesizeSpectrum(ReferenceSynth(), DefaultSpectrumLo, DefaultSpectrumHi,
		DefaultPerDecade, 0.0, 1)
	masks := []model.BandMask{{FreqLoHz: 0.1, FreqHiHz: 1000, Status: model.BandMaskActive}}
	c := synthRQ()
	obj := &Objective{Compiled: c, Points: BuildDataPoints(pts, masks)}
	active := obj.ActiveCount()
	if active >= len(pts) {
		t.Fatalf("屏蔽后活跃点数应减少: %d >= %d", active, len(pts))
	}
	if len(obj.Residuals(c.Initial)) != 2*active {
		t.Fatalf("残差维度应为 %d，实际 %d", 2*active, len(obj.Residuals(c.Initial)))
	}
}
