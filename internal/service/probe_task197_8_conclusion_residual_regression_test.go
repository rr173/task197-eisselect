package service_test

import (
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug08_ConclusionRequiresResidualEvidence(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	ds := createDataset(t, app, "no-diagnostics")
	top1 := createTopology(t, app, "R1")
	top2 := createTopology(t, app, "R2")
	fit1 := createConvergedFit(t, app, ds.ID, top1.ID)
	fit2 := createConvergedFit(t, app, ds.ID, top2.ID)
	if _, _, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: ds.ID,
		Candidates: []model.ConclusionCandidate{{FitID: fit1.ID, TopologyID: top1.ID}, {FitID: fit2.ID, TopologyID: top2.ID}},
	}); err == nil {
		t.Fatal("created a conclusion without residual diagnostics")
	}
}

func createDataset(t *testing.T, app *service.App, name string) *model.Dataset {
	t.Helper()
	ds, err := app.CreateDataset(model.CreateDatasetRequest{Name: name, Temperature: 25, SoC: 80, Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}}})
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
	return fit
}
