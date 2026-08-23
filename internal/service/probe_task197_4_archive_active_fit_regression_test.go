package service_test

import (
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug04_ArchiveRejectsDatasetWithActiveFit(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	ds, top := seedDatasetAndTopology(t, app)
	if _, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ArchiveDataset(ds.ID); err == nil {
		t.Fatal("archived a dataset that still has an active fit")
	}
}

func seedDatasetAndTopology(t *testing.T, app *service.App) (*model.Dataset, *model.Topology) {
	t.Helper()
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "active-fit", Temperature: 25, SoC: 80,
		Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	top, _, err := app.CreateTopology(model.CreateTopologyRequest{
		Name: "R", Nodes: []model.NodeRequest{{Kind: model.ElementResistor, Params: []model.ElementParam{{Name: "R", Initial: 10, Lo: 1, Hi: 100}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return ds, top
}
