package store

// migrate 建表并做轻量迁移。当前版本为单轮全量建表；
// 未来如需演进 schema，在此按版本号叠加增量迁移。
func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS datasets (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	temperature REAL NOT NULL,
	soc         REAL NOT NULL,
	status      TEXT NOT NULL DEFAULT 'uploaded',
	hash        TEXT NOT NULL UNIQUE,
	point_count INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS spectrum_points (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	dataset_id  INTEGER NOT NULL REFERENCES datasets(id) ON DELETE CASCADE,
	frequency_hz REAL NOT NULL,
	real_ohm    REAL NOT NULL,
	imag_ohm    REAL NOT NULL,
	UNIQUE (dataset_id, frequency_hz)
);
CREATE INDEX IF NOT EXISTS idx_points_dataset ON spectrum_points(dataset_id);

CREATE TABLE IF NOT EXISTS topologies (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status      TEXT NOT NULL DEFAULT 'draft',
	element_count INTEGER NOT NULL DEFAULT 0,
	param_count   INTEGER NOT NULL DEFAULT 0,
	nodes_json  TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS fit_tasks (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	dataset_id   INTEGER NOT NULL REFERENCES datasets(id),
	topology_id  INTEGER NOT NULL REFERENCES topologies(id),
	status       TEXT NOT NULL DEFAULT 'queued',
	iterations   INTEGER NOT NULL DEFAULT 0,
	objective    REAL NOT NULL DEFAULT 0,
	chi_squared  REAL NOT NULL DEFAULT 0,
	params_json  TEXT NOT NULL DEFAULT '',
	residual_json TEXT NOT NULL DEFAULT '',
	message      TEXT NOT NULL DEFAULT '',
	created_at   TEXT NOT NULL,
	updated_at   TEXT NOT NULL,
	UNIQUE (dataset_id, topology_id, status)
);
-- 同一数据集+拓扑只允许一个活动（排队/运行中）任务，防止并发重复拟合。
CREATE UNIQUE INDEX IF NOT EXISTS idx_fit_active
	ON fit_tasks(dataset_id, topology_id)
	WHERE status IN ('queued', 'running');

CREATE TABLE IF NOT EXISTS fit_iterations (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id    INTEGER NOT NULL REFERENCES fit_tasks(id) ON DELETE CASCADE,
	iter_no    INTEGER NOT NULL,
	objective  REAL NOT NULL,
	params_json TEXT NOT NULL DEFAULT '',
	step_norm  REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	UNIQUE (task_id, iter_no)
);
CREATE INDEX IF NOT EXISTS idx_iterations_task ON fit_iterations(task_id);

CREATE TABLE IF NOT EXISTS band_masks (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	dataset_id INTEGER NOT NULL REFERENCES datasets(id) ON DELETE CASCADE,
	freq_lo_hz REAL NOT NULL,
	freq_hi_hz REAL NOT NULL,
	reason     TEXT NOT NULL DEFAULT '',
	status     TEXT NOT NULL DEFAULT 'active',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_masks_dataset ON band_masks(dataset_id);

CREATE TABLE IF NOT EXISTS residual_analyses (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id       INTEGER NOT NULL REFERENCES fit_tasks(id) ON DELETE CASCADE,
	dataset_id    INTEGER NOT NULL,
	topology_id   INTEGER NOT NULL,
	kind          TEXT NOT NULL,
	chi_squared   REAL NOT NULL DEFAULT 0,
	reduced_chi2  REAL NOT NULL DEFAULT 0,
	weighted_rms  REAL NOT NULL DEFAULT 0,
	r_squared     REAL NOT NULL DEFAULT 0,
	dof           INTEGER NOT NULL DEFAULT 0,
	worst_band_lo REAL NOT NULL DEFAULT 0,
	worst_band_hi REAL NOT NULL DEFAULT 0,
	worst_band_bias REAL NOT NULL DEFAULT 0,
	summary       TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_residuals_task ON residual_analyses(task_id);

CREATE TABLE IF NOT EXISTS conclusions (
	id                  INTEGER PRIMARY KEY AUTOINCREMENT,
	dataset_id          INTEGER NOT NULL REFERENCES datasets(id),
	selected_fit_id     INTEGER NOT NULL,
	selected_topology_id INTEGER NOT NULL,
	status              TEXT NOT NULL DEFAULT 'comparing',
	rationale           TEXT NOT NULL DEFAULT '',
	version             INTEGER NOT NULL DEFAULT 1,
	supersedes_id       INTEGER NOT NULL DEFAULT 0,
	created_at          TEXT NOT NULL,
	updated_at          TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_conclusions_dataset ON conclusions(dataset_id);
`
	_, err := s.db.Exec(schema)
	return err
}
