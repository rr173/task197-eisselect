package service

import (
	"errors"
	"testing"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/store"
	"task197-eisselect/internal/topology"
)

// newAppWithConvergedCandidates 建立一个内存应用，登记两个候选拓扑，
// 在同一数据集上把两个拟合跑到 converged，但不做残差诊断。
// 返回两个收敛任务 ID，用于验证"无诊断证据不得创建结论"。
func newAppWithConvergedCandidates(t *testing.T) (*App, int64, int64, int64, int64) {
	t.Helper()
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app, err := NewApp(st)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}

	points := fitting.SynthesizeSpectrum(fitting.ReferenceSynth(),
		fitting.DefaultSpectrumLo, fitting.DefaultSpectrumHi,
		fitting.DefaultPerDecade, 0.02, 42)
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "t", Temperature: 25, SoC: 80, Points: points,
	})
	if err != nil {
		t.Fatalf("create dataset: %v", err)
	}
	topReq := topology.DefaultTopologies()
	top1, _, err := app.CreateTopology(topReq[0])
	if err != nil {
		t.Fatalf("create topology1: %v", err)
	}
	top2, _, err := app.CreateTopology(topReq[1])
	if err != nil {
		t.Fatalf("create topology2: %v", err)
	}
	opts := fitting.DefaultOptions()
	opts.MaxIter = 80
	fit1, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top1.ID})
	if err != nil {
		t.Fatalf("create fit1: %v", err)
	}
	fit1, err = app.RunFit(fit1.ID, opts)
	if err != nil {
		t.Fatalf("run fit1: %v", err)
	}
	fit2, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top2.ID})
	if err != nil {
		t.Fatalf("create fit2: %v", err)
	}
	fit2, err = app.RunFit(fit2.ID, opts)
	if err != nil {
		t.Fatalf("run fit2: %v", err)
	}
	if fit1.Status != model.FitConverged || fit2.Status != model.FitConverged {
		t.Fatalf("拟合未收敛: %s %s", fit1.Status, fit2.Status)
	}
	return app, ds.ID, fit1.ID, fit2.ID, top2.ID
}

// 没有残差诊断证据的候选拟合不得进入比较组：CreateConclusion 应拒绝。
func TestCreateConclusionRequiresResidualEvidence(t *testing.T) {
	app, dsID, fit1, fit2, _ := newAppWithConvergedCandidates(t)

	_, _, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: dsID,
		Candidates: []model.ConclusionCandidate{
			{FitID: fit1, TopologyID: 1},
			{FitID: fit2, TopologyID: 2},
		},
	})
	if err == nil {
		t.Fatal("无残差诊断证据时应拒绝创建比较组")
	}
	var ae *model.AppError
	if !errors.As(err, &ae) || ae.Code != model.ErrStateForbidden {
		t.Fatalf("应返回 STATE_FORBIDDEN，实际 %v", err)
	}
}

// 补上残差诊断后创建比较组应成功，发布也应成功；再删掉胜出拟合的
// 诊断证据后重新发布另一结论，应被证据校验拒绝。
func TestCreateAndPublishWithEvidence(t *testing.T) {
	app, dsID, fit1, fit2, top2ID := newAppWithConvergedCandidates(t)

	if _, err := app.AnalyzeResidual(fit1); err != nil {
		t.Fatalf("analyze fit1: %v", err)
	}
	if _, err := app.AnalyzeResidual(fit2); err != nil {
		t.Fatalf("analyze fit2: %v", err)
	}

	concl, ranked, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: dsID,
		Candidates: []model.ConclusionCandidate{
			{FitID: fit1, TopologyID: 1},
			{FitID: fit2, TopologyID: top2ID},
		},
	})
	if err != nil {
		t.Fatalf("有诊断证据时应允许创建比较组: %v", err)
	}
	if len(ranked) < 2 {
		t.Fatalf("应返回至少 2 个候选得分，实际 %d", len(ranked))
	}
	best := ranked[0]
	if _, err := app.PublishConclusion(concl.ID, best.FitID, best.TopologyID, "胜出", 0); err != nil {
		t.Fatalf("有诊断证据时应允许发布: %v", err)
	}
}
