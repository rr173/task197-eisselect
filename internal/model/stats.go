package model

// Stats 是系统级统计摘要，供状态页与自检使用。
type Stats struct {
	Datasets     int `json:"datasets"`
	Points       int `json:"points"`
	Topologies   int `json:"topologies"`
	FitTasks     int `json:"fit_tasks"`
	Converged    int `json:"converged_fits"`
	Masks        int `json:"masks"`
	Conclusions  int `json:"conclusions"`
	Published    int `json:"published_conclusions"`
}

// VersionInfo 返回服务与工具链版本信息。
type VersionInfo struct {
	Service    string `json:"service"`
	GoVersion  string `json:"go_version"`
	SQLiteVer  string `json:"sqlite_version"`
	APIVersion string `json:"api_version"`
}
