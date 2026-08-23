package service_test

import (
	"testing"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug09_RecoveryContinuesAfterPersistedIteration(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := app.CreateDataset(model.CreateDatasetRequest{Name: "checkpoint", Temperature: 25, SoC: 80, Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}, {FrequencyHz: 3, Real: 12, Imag: -3}}})
	if err != nil {
		t.Fatal(err)
	}
	top, _, err := app.CreateTopology(model.CreateTopologyRequest{Name: "R", Nodes: []model.NodeRequest{{Kind: model.ElementResistor, Params: []model.ElementParam{{Name: "R", Initial: 10, Lo: 1, Hi: 100}}}}})
	if err != nil {
		t.Fatal(err)
	}
	fit, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec("UPDATE fit_tasks SET status='running' WHERE id=?", fit.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveIteration(fit.ID, model.FitIteration{TaskID: fit.ID, IterNo: 5, Objective: 0.1, ParamsJSON: `{"R":10}`, StepNorm: 0.01, CreatedAt: store.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.NewApp(st); err != nil {
		t.Fatal(err)
	}
	if _, err := app.RunFit(fit.ID, fitting.LMOptions{MaxIter: 1, FTol: 1e-12, XTol: 1e-12, LambdaInit: 1e-3, LambdaMin: 1e-12, LambdaMax: 1e12, GradTol: 1e-12, StepH: 1e-6}); err != nil {
		t.Fatal(err)
	}
	iterations, err := app.GetFitIterations(fit.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range iterations {
		if it.IterNo < 5 {
			t.Fatalf("recovery rewound iteration cursor to %d: %+v", it.IterNo, iterations)
		}
	}
}
