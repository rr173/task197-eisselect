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
