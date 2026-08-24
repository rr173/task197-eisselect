package service

import (
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
)

// CreateDataset 创建数据集：校验谱点、计算哈希、幂等去重、入库。
//
// 幂等语义：同哈希（同条件同谱点）重复上传返回既有数据集，
// 不重复拟合（需求约束）。并发上传同一谱时，FindByHash 与
// Store.CreateDataset 之间存在 TOCTOU 窗口——竞速失败方会在
// 唯一约束上冲突，此时由 Store 层重读既有记录返回，保证所有
// 并发请求收敛到同一条数据集，而非报错。本方法本身无共享可变状态。
func (a *App) CreateDataset(req model.CreateDatasetRequest) (*model.Dataset, error) {
	pts, err := spectrum.ValidatePoints(req.Points)
	if err != nil {
		return nil, err
	}
	hash := spectrum.HashPoints(pts)
	if existing, err := a.Store.FindByHash(hash); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}
	req.Points = pts
	return a.Store.CreateDataset(req, hash)
}

// GetDataset 查询数据集详情。
func (a *App) GetDataset(id int64) (*model.Dataset, error) {
	return a.Store.GetDataset(id)
}

// ListDatasets 列出数据集。
func (a *App) ListDatasets() ([]model.Dataset, error) {
	return a.Store.ListDatasets()
}

// GetDatasetPoints 返回数据集谱点。
func (a *App) GetDatasetPoints(id int64) ([]model.Point, error) {
	if _, err := a.Store.GetDataset(id); err != nil {
		return nil, err
	}
	return a.Store.GetPoints(id)
}

// ArchiveDataset 归档数据集。归档是终态：仅允许从 ready 迁移。
func (a *App) ArchiveDataset(id int64) (*model.Dataset, error) {
	ds, err := a.Store.GetDataset(id)
	if err != nil {
		return nil, err
	}
	if ds.Status == model.DatasetArchived {
		return ds, nil
	}
	if ds.Status != model.DatasetReady {
		return nil, model.Errorf(model.ErrStateForbidden,
			"数据集状态 %s 不可归档", ds.Status)
	}
	return a.Store.SetDatasetStatus(id, model.DatasetArchived)
}

// DatasetHash 按 ID 返回数据集内容哈希（幂等标识）。
func (a *App) DatasetHash(id int64) (string, error) {
	ds, err := a.Store.GetDataset(id)
	if err != nil {
		return "", err
	}
	return ds.Hash, nil
}
