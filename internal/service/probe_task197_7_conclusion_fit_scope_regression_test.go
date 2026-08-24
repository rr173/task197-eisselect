package service_test

import (
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug07_PublishRejectsFitFromAnotherDataset(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	ds1 := createDataset(t, app, "scope-a")
	ds2 := createDataset(t, app, "scope-b")
	top1 := createTopology(t, app, "A")
	top2 := createTopology(t, app, "B")
	fit1 := createConvergedFit(t, app, ds1.ID, top1.ID)
	fit2 := createConvergedFit(t, app, ds1.ID, top2.ID)
	wrongFit := createConvergedFit(t, app, ds2.ID, top1.ID)
	concl, _, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: ds1.ID,
		Candidates: []model.ConclusionCandidate{{FitID: fit1.ID, TopologyID: top1.ID}, {FitID: fit2.ID, TopologyID: top2.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.PublishConclusion(concl.ID, wrongFit.ID, top1.ID, "wrong dataset", 0); err == nil {
		t.Fatalf("published fit %d from dataset %d into dataset %d", wrongFit.ID, ds2.ID, ds1.ID)
	}
}

func createDataset(t *testing.T, app *service.App, name string) *model.Dataset {
	t.Helper()
	real1 := 10.0
	if name == "scope-b" {
		real1 = 20
	}
	ds, err := app.CreateDataset(model.CreateDatasetRequest{Name: name, Temperature: 25, SoC: 80, Points: []model.Point{{FrequencyHz: 1, Real: real1, Imag: -1}, {FrequencyHz: 2, Real: real1 + 1, Imag: -2}}})
	if err != nil {
		t.Fatal(err)
	}
	return ds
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
	fit, err = app.Store.GetFitTask(fit.ID)
	if err != nil {
		t.Fatal(err)
	}
	return fit
}
