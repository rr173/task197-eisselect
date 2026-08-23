// Package service 编排数据管理、拓扑管理、拟合执行、残差诊断与
// 结论发布五个领域，并向 HTTP 层暴露业务方法。
package service

import (
	"task197-eisselect/internal/store"
)

// App 是应用的服务根对象，持有持久化层与配置。
type App struct {
	Store *store.Store
}

// NewApp 构造服务根对象，并执行重启恢复（running 任务回退 queued）。
func NewApp(st *store.Store) (*App, error) {
	a := &App{Store: st}
	if err := st.RecoverRunningToQueued(); err != nil {
		return nil, err
	}
	return a, nil
}
