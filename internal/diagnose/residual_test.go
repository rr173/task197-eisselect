package diagnose

import (
	"testing"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

func TestAnalyzeGoodFitIsRandom(t *testing.T) {
	pts := fitting.SynthesizeSpectrum(fitting.ReferenceSynth(),
		fitting.DefaultSpectrumLo, fitting.DefaultSpectrumHi,
		fitting.DefaultPerDecade, 0.02, 42)
	// 与真值同构的拓扑 + 收敛参数 → 残差应为 random。
	top := &model.Topology{ID: 1, Name: "R-RQ"}
	p := fitting.ReferenceSynth()
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: topology.ParamR, Initial: p.Rs, Lo: 1, Hi: 1000}}},
		{Order: 1, Kind: model.ElementParallel, Parallel: []model.CircuitElement{
			{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
				{Name: topology.ParamR, Initial: p.Rct, Lo: 10, Hi: 2000}}},
			{Order: 1, Kind: model.ElementCPE, Params: []model.ElementParam{
				{Name: topology.ParamY0, Initial: p.CPEY0, Lo: 1e-6, Hi: 1},
				{Name: topology.ParamN, Initial: p.CPEN, Lo: 0.1, Hi: 1.0}}},
		}},
	}
	c, err := topology.Compile(top, nodes)
	if err != nil {
		t.Fatal(err)
	}
	obj := &fitting.Objective{Compiled: c, Points: fitting.BuildDataPoints(pts, nil)}
	res := Analyze(obj, c.Initial, c.FreeParamCount())
	if res.Kind != model.ResidualRandom {
		t.Fatalf("好拟合应判定 random，实际 %s（summary=%s）", res.Kind, res.Summary)
	}
	if res.RSquared <= 0.9 {
		t.Fatalf("R² 应接近 1，实际 %f", res.RSquared)
	}
}

func TestPickLatestRequiresRealEvidence(t *testing.T) {
	// 空诊断列表 → 无证据。
	if _, ok := PickLatest(nil); ok {
		t.Fatal("空诊断列表不应提供证据")
	}
	// 全为零统计量的占位诊断 → 不算证据。
	empty := []model.ResidualAnalysis{
		{ID: 1, Kind: model.ResidualRandom}, // DOF=0 且所有统计量=0
	}
	if _, ok := PickLatest(empty); ok {
		t.Fatal("零统计量的空诊断不应作为证据")
	}
	// inconclusive 即便带统计量也不算已完成的诊断证据。
	incon := []model.ResidualAnalysis{
		{ID: 2, Kind: model.ResidualInconclusive, DegreesOfFreedom: 12, RSquared: 0.5},
	}
	if _, ok := PickLatest(incon); ok {
		t.Fatal("inconclusive 诊断不应作为证据")
	}
	// 真实完成的诊断（带自由度与统计量）→ 取最新。
	good := []model.ResidualAnalysis{
		{ID: 3, Kind: model.ResidualSystematic, DegreesOfFreedom: 10, RSquared: 0.8},
		{ID: 4, Kind: model.ResidualRandom, DegreesOfFreedom: 12, RSquared: 0.99},
	}
	got, ok := PickLatest(good)
	if !ok {
		t.Fatal("有效诊断应作为证据返回")
	}
	if got.ID != 4 {
		t.Fatalf("应取最新诊断 #4，实际 #%d", got.ID)
	}
	// 仅卡方非零也算真实证据（DOF 未单独记录时）。
	chiOnly := []model.ResidualAnalysis{
		{ID: 5, Kind: model.ResidualRandom, ChiSquared: 1.5},
	}
	if _, ok := PickLatest(chiOnly); !ok {
		t.Fatal("带非零卡方的诊断应作为证据")
	}
}

func TestCompareScoresRanking(t *testing.T) {
	cands := []ScoreParams{
		{FitID: 1, TopologyID: 1, TopologyName: "A", RSquared: 0.95, WeightedRMS: 0.05, ParamCount: 3},
		{FitID: 2, TopologyID: 2, TopologyName: "B", RSquared: 0.99, WeightedRMS: 0.02, ParamCount: 5},
		{FitID: 3, TopologyID: 3, TopologyName: "C", RSquared: 0.90, WeightedRMS: 0.10, ParamCount: 2},
	}
	ranked := CompareScores(cands)
	if ranked[0].FitID != 2 {
		t.Fatalf("B 应排第一，实际 %d", ranked[0].FitID)
	}
	if ranked[2].FitID != 3 {
		t.Fatalf("C 应排最后，实际 %d", ranked[2].FitID)
	}
}
