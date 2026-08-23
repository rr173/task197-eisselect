package service_test

import (
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug06_ArchivedDatasetRejectsNewMask(t *testing.T) {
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
		Name: "archived-mask", Temperature: 25, SoC: 80,
		Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.ArchiveDataset(ds.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateMask(model.CreateMaskRequest{DatasetID: ds.ID, FreqLoHz: 1, FreqHiHz: 2, Reason: "late"}); err == nil {
		t.Fatal("created a mask for an archived dataset")
	}
}
