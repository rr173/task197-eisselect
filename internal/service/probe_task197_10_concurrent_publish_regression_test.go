package service_test

import (
	"sync"
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug10_ConcurrentConclusionPublishHasSingleWinner(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := app.CreateDataset(model.CreateDatasetRequest{Name: "publish-race", Temperature: 25, SoC: 80, Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}}})
	if err != nil {
		t.Fatal(err)
	}
	top1 := createTopology(t, app, "P1")
	top2 := createTopology(t, app, "P2")
	fit1 := createConvergedFit(t, app, ds.ID, top1.ID)
	fit2 := createConvergedFit(t, app, ds.ID, top2.ID)
	c1, _, err := app.CreateConclusion(model.CreateConclusionRequest{DatasetID: ds.ID, Candidates: []model.ConclusionCandidate{{FitID: fit1.ID, TopologyID: top1.ID}, {FitID: fit2.ID, TopologyID: top2.ID}}})
	if err != nil {
		t.Fatal(err)
	}
	c2, _, err := app.CreateConclusion(model.CreateConclusionRequest{DatasetID: ds.ID, Candidates: []model.ConclusionCandidate{{FitID: fit1.ID, TopologyID: top1.ID}, {FitID: fit2.ID, TopologyID: top2.ID}}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, id := range []int64{c1.ID, c2.ID} {
		wg.Add(1)
		go func(conclusionID int64) {
			defer wg.Done()
			_, err := app.PublishConclusion(conclusionID, fit1.ID, top1.ID, "winner", 0)
			errs <- err
		}(id)
	}
	wg.Wait()
	close(errs)
	list, err := app.ListConclusions()
	if err != nil {
		t.Fatal(err)
	}
	published := 0
	for _, c := range list {
		if c.Status == model.StatusPublished {
			published++
		}
	}
	if published != 1 {
		t.Fatalf("published conclusions=%d, want exactly one; errors=%v", published, collectErrors(errs))
	}
}

func collectErrors(ch <-chan error) []error {
	var out []error
	for err := range ch {
		if err != nil {
			out = append(out, err)
		}
	}
	return out
}

func createTopology(t *testing.T, app *service.App, name string) *model.Topology {
	t.Helper()
	top, _, err := app.CreateTopology(model.CreateTopologyRequest{Name: name, Nodes: []model.NodeRequest{{Kind: model.ElementResistor, Params: []model.ElementParam{{Name: "R", Initial: 10, Lo: 1, Hi: 100}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return top
}

func createConvergedFit(t *testing.T, app *service.App, datasetID, topologyID int64) *model.FitTask {
	t.Helper()
	fit, err := app.CreateFit(model.CreateFitRequest{DatasetID: datasetID, TopologyID: topologyID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Store.DB().Exec("UPDATE fit_tasks SET status='converged' WHERE id=?", fit.ID); err != nil {
		t.Fatal(err)
	}
	return fit
}
