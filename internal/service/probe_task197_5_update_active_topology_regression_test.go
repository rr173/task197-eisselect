package service_test

import (
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug05_UpdateRejectsTopologyWithActiveFit(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "topology-lock", Temperature: 25, SoC: 80,
		Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	top, nodes, err := app.CreateTopology(model.CreateTopologyRequest{
		Name: "R", Description: "original",
		Nodes: []model.NodeRequest{{Kind: model.ElementResistor, Params: []model.ElementParam{{Name: "R", Initial: 10, Lo: 1, Hi: 100}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top.ID}); err != nil {
		t.Fatal(err)
	}
	_, _, err = app.UpdateTopology(top.ID, model.UpdateTopologyRequest{Description: "changed", Nodes: []model.NodeRequest{{Kind: nodes[0].Kind, Params: nodes[0].Params}}})
	if err == nil {
		t.Fatal("updated a topology referenced by an active fit")
	}
}
