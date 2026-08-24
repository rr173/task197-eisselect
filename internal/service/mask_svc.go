package service

import (
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
)

// CreateMask 登记频段屏蔽。
//
// 归档数据集只能查询，不能再新增频段屏蔽：归档是终态快照，
// 屏蔽会改写后续拟合/残差的权重集，破坏归档快照的可复现性。
// 此处为屏蔽创建入口的边界校验；持久化层另有一道防御。
func (a *App) CreateMask(req model.CreateMaskRequest) (*model.BandMask, error) {
	ds, err := a.Store.GetDataset(req.DatasetID)
	if err != nil {
		return nil, err
	}
	if ds.Status == model.DatasetArchived {
		return nil, model.Errorf(model.ErrStateForbidden,
			"数据集 %d 已归档，不可新增频段屏蔽（仅可查询）", req.DatasetID)
	}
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
