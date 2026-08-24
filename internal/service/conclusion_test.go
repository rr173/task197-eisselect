package service

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/store"
	"task197-eisselect/internal/topology"
)

// TestBug10_ConcurrentConclusionPublishHasSingleWinner 验证 bug10 的修复：
// 同一数据集上同时发布两个候选结论时，必须有且仅有一个发布成功，
// 另一个以冲突失败，且 -race 不应报告共享状态竞争。
//
// 复现路径（修复前）：
//
//	service.(*App).PublishConclusion
//	  -> conclusion.ValidatePublish   // 写包级 lastPublishStatus + runtime.Gosched()
//									 // 两个 goroutine 并发写 → DATA RACE
//	  -> store.SetConclusionPublished // 无条件 UPDATE，两个都成功
//
// 修复后：
//   - ValidatePublish 为纯函数，无包级状态；
//   - PublishConclusion 按数据集加锁串行化"检查 → 发布"；
//   - SetConclusionPublished 条件 UPDATE（仅 candidate/comparing 可迁移）做第二道防线。
func TestBug10_ConcurrentConclusionPublishHasSingleWinner(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app, err := NewApp(st)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}

	// 复用 smoke 的合成谱与内置拓扑，搭建一个可发布的候选结论环境。
	pts := fitting.SynthesizeSpectrum(fitting.ReferenceSynth(),
		fitting.DefaultSpectrumLo, fitting.DefaultSpectrumHi,
		fitting.DefaultPerDecade, 0.02, 42)
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "bug10-ds", Temperature: 25, SoC: 80, Points: pts,
	})
	if err != nil {
		t.Fatalf("create dataset: %v", err)
	}
	topReq := topology.DefaultTopologies()
	topRC, _, err := app.CreateTopology(topReq[0])
	if err != nil {
		t.Fatalf("create topology R-RC: %v", err)
	}
	topRCQ, _, err := app.CreateTopology(topReq[1])
	if err != nil {
		t.Fatalf("create topology R-RQ: %v", err)
	}
	fit1, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: topRC.ID})
	if err != nil {
		t.Fatalf("create fit1: %v", err)
	}
	fit2, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: topRCQ.ID})
	if err != nil {
		t.Fatalf("create fit2: %v", err)
	}
	opts := fitting.DefaultOptions()
	opts.MaxIter = 80
	if fit1, err = app.RunFit(fit1.ID, opts); err != nil {
		t.Fatalf("run fit1: %v", err)
	}
	if fit2, err = app.RunFit(fit2.ID, opts); err != nil {
		t.Fatalf("run fit2: %v", err)
	}
	if fit1.Status != model.FitConverged || fit2.Status != model.FitConverged {
		t.Fatalf("拟合未收敛：fit1=%s fit2=%s", fit1.Status, fit2.Status)
	}

	// 在同一数据集上创建两个独立的候选结论，各自绑定一个收敛拟合。
	// 它们都处于 candidate 可发布状态，且此时数据集尚无已发布结论。
	concl1, _, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: ds.ID,
		Candidates: []model.ConclusionCandidate{
			{FitID: fit1.ID, TopologyID: topRC.ID},
			{FitID: fit2.ID, TopologyID: topRCQ.ID},
		},
	})
	if err != nil {
		t.Fatalf("create conclusion1: %v", err)
	}
	concl2, _, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: ds.ID,
		Candidates: []model.ConclusionCandidate{
			{FitID: fit2.ID, TopologyID: topRCQ.ID},
			{FitID: fit1.ID, TopologyID: topRC.ID},
		},
	})
	if err != nil {
		t.Fatalf("create conclusion2: %v", err)
	}
	// 预绑定候选，使发布路径不依赖外部入参的 SelectedFitID。
	if _, err := app.Store.SetConclusionCandidate(concl1.ID, fit1.ID, topRC.ID, "c1"); err != nil {
		t.Fatalf("bind conclusion1: %v", err)
	}
	if _, err := app.Store.SetConclusionCandidate(concl2.ID, fit2.ID, topRCQ.ID, "c2"); err != nil {
		t.Fatalf("bind conclusion2: %v", err)
	}

	var success, failed int64
	var wg sync.WaitGroup
	// 用一个已就绪的 barrier 让两个发布尽量同时起步，最大化竞争窗口。
	start := make(chan struct{})
	publish := func(id int64) {
		defer wg.Done()
		<-start
		_, err := app.PublishConclusion(id, 0, 0, "bug10 并发发布", 0)
		if err == nil {
			atomic.AddInt64(&success, 1)
		} else {
			atomic.AddInt64(&failed, 1)
		}
	}
	wg.Add(2)
	go publish(concl1.ID)
	go publish(concl2.ID)
	close(start) // 释放两个 goroutine
	wg.Wait()

	if success != 1 || failed != 1 {
		t.Fatalf("期望恰好 1 个成功 + 1 个失败，实际成功=%d 失败=%d", success, failed)
	}

	// 数据集最终应恰好有一个已发布结论。
	pub, err := app.Store.PublishedConclusion(ds.ID)
	if err != nil {
		t.Fatalf("query published: %v", err)
	}
	if pub == nil {
		t.Fatal("并发发布后应存在已发布结论")
	}
	if pub.Status != model.StatusPublished {
		t.Fatalf("已发布结论状态错误：%s", pub.Status)
	}

	// 失败的那个应保持非 published（仍为 candidate），即"保持冲突失败"。
	c1, _ := app.Store.GetConclusion(concl1.ID)
	c2, _ := app.Store.GetConclusion(concl2.ID)
	publishedCount := 0
	for _, c := range []*model.Conclusion{c1, c2} {
		if c.Status == model.StatusPublished {
			publishedCount++
		}
	}
	if publishedCount != 1 {
		t.Fatalf("期望两个结论中恰好 1 个为 published，实际 %d", publishedCount)
	}

	// 失败的发布返回的应是非 nil 错误（冲突类）。
	// 再次发布同一个仍为 candidate 的结论，应因数据集已有 published 而失败。
	var loserID int64
	if c1.Status == model.StatusPublished {
		loserID = concl2.ID
	} else {
		loserID = concl1.ID
	}
	_, err = app.PublishConclusion(loserID, 0, 0, "重发应失败", 0)
	if err == nil {
		t.Fatal("对已发布数据集的失败结论再次发布应被拒绝")
	}
	// 必须是冲突/已发布类错误，而非 INTERNAL。
	var ae *model.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("失败错误应为 *model.AppError，实际 %T: %v", err, err)
	}
	if ae.Code != model.ErrAlreadyPublished && ae.Code != model.ErrConflict {
		t.Fatalf("失败错误码应为 ALREADY_PUBLISHED/CONFLICT，实际 %s", ae.Code)
	}
}
