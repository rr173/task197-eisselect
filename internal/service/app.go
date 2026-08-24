// Package service 编排数据管理、拓扑管理、拟合执行、残差诊断与
// 结论发布五个领域，并向 HTTP 层暴露业务方法。
package service

import (
	"sync"

	"task197-eisselect/internal/store"
)

// App 是应用的服务根对象，持有持久化层与配置。
type App struct {
	Store *store.Store

	// publishMu 按"数据集"串行化结论发布：同一数据集上并发发布两个
	// 候选结论时，只有先拿到锁的那个能进入"检查是否有已发布结论 → 发布"
	// 的临界区，后到的会在临界区内看到前者刚刚写入的已发布结论，从而
	// 以 ErrAlreadyPublished 失败——保证单一胜出者。
	// publishGuards 保护 publishMu 这个 map 自身的并发访问。
	publishMu     sync.Mutex
	publishGuards map[int64]*sync.Mutex
}

// NewApp 构造服务根对象，并执行重启恢复（running 任务回退 queued）。
func NewApp(st *store.Store) (*App, error) {
	a := &App{Store: st, publishGuards: make(map[int64]*sync.Mutex)}
	if err := st.RecoverRunningToQueued(); err != nil {
		return nil, err
	}
	return a, nil
}

// lockDataset 获取（并按需创建）某数据集的发布互斥锁，返回解锁函数。
// 锁实例缓存在 publishGuards 中复用，避免每次发布新建。
func (a *App) lockDataset(datasetID int64) func() {
	a.publishMu.Lock()
	mu, ok := a.publishGuards[datasetID]
	if !ok {
		mu = &sync.Mutex{}
		a.publishGuards[datasetID] = mu
	}
	a.publishMu.Unlock()
	mu.Lock()
	return mu.Unlock
}
