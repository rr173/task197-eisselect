package service

import (
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
)

// CreateDataset 创建数据集：校验谱点、计算哈希、幂等去重、入库。
//
// 幂等语义：同哈希（同条件同谱点）重复上传返回既有数据集，
// 不重复拟合（需求约束）。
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

// ArchiveDataset 归档数据集。归档是终态，必须满足两个前置约束：
//   - 数据集当前处于 ready；
//   - 数据集没有排队或运行中的拟合任务（活动拟合生命周期未结束前不得归档）。
//
// 检查活动任务与写入终态在同一事务内完成（Store.ArchiveDatasetIfQuiet），
// 避免与并发新建拟合任务之间的 TOCTOU 竞态。已归档时幂等返回。
func (a *App) ArchiveDataset(id int64) (*model.Dataset, error) {
	return a.Store.ArchiveDatasetIfQuiet(id)
}

// DatasetHash 按 ID 返回数据集内容哈希（幂等标识）。
func (a *App) DatasetHash(id int64) (string, error) {
	ds, err := a.Store.GetDataset(id)
	if err != nil {
		return "", err
	}
	return ds.Hash, nil
}
