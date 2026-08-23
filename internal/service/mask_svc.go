package service

import (
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
)

// CreateMask 登记频段屏蔽。
func (a *App) CreateMask(req model.CreateMaskRequest) (*model.BandMask, error) {
	return a.Store.CreateMask(req)
}

// ListMasks 查询数据集的激活屏蔽。
func (a *App) ListMasks(datasetID int64) ([]model.BandMask, error) {
	if _, err := a.Store.GetDataset(datasetID); err != nil {
		return nil, err
	}
	return a.Store.ListMasks(datasetID)
}

// RemoveMask 移除屏蔽（软删除）。
func (a *App) RemoveMask(id int64) (*model.BandMask, error) {
	return a.Store.RemoveMask(id)
}

// MaskImpact 统计屏蔽影响到的谱点数量。
func (a *App) MaskImpact(datasetID int64) (model.MaskStats, error) {
	points, err := a.Store.GetPoints(datasetID)
	if err != nil {
		return model.MaskStats{}, err
	}
	masks, err := a.Store.ListMasks(datasetID)
	if err != nil {
		return model.MaskStats{}, err
	}
	return spectrum.MaskStats(points, masks), nil
}
