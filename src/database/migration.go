package database

import (
	"log"
)

func RunMigrations() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS meter_readings (
			id TEXT PRIMARY KEY,
			meter_code TEXT NOT NULL,
			meter_name TEXT NOT NULL,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			reading REAL NOT NULL DEFAULT 0,
			prev_reading REAL NOT NULL DEFAULT 0,
			consumption REAL NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT '正常',
			is_suspicious INTEGER NOT NULL DEFAULT 0,
			suspicious_reason TEXT,
			reading_time DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS area_pipelines (
			id TEXT PRIMARY KEY,
			pipeline_code TEXT NOT NULL UNIQUE,
			pipeline_name TEXT NOT NULL,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '正常',
			length REAL NOT NULL DEFAULT 0,
			material TEXT NOT NULL,
			installed_date DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS leakage_suspects (
			id TEXT PRIMARY KEY,
			suspect_code TEXT NOT NULL UNIQUE,
			suspect_name TEXT NOT NULL,
			meter_code TEXT NOT NULL,
			meter_name TEXT NOT NULL,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			level TEXT NOT NULL DEFAULT '低',
			status TEXT NOT NULL DEFAULT '待复核',
			handler TEXT,
			handler_phone TEXT,
			increase_rate REAL NOT NULL DEFAULT 0,
			night_min_flow REAL NOT NULL DEFAULT 0,
			adjacent_diff REAL NOT NULL DEFAULT 0,
			suspicious_score REAL NOT NULL DEFAULT 0,
			assigned_time DATETIME,
			completed_time DATETIME,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS review_tasks (
			id TEXT PRIMARY KEY,
			task_code TEXT NOT NULL UNIQUE,
			task_name TEXT NOT NULL,
			suspect_id TEXT NOT NULL,
			suspect_code TEXT NOT NULL,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			handler TEXT NOT NULL,
			window_start DATETIME NOT NULL,
			window_end DATETIME NOT NULL,
			status TEXT NOT NULL DEFAULT '待复核',
			priority INTEGER NOT NULL DEFAULT 0,
			overdue_level INTEGER NOT NULL DEFAULT 0,
			remark TEXT,
			review_result TEXT,
			completed_at DATETIME,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS repair_orders (
			id TEXT PRIMARY KEY,
			order_code TEXT NOT NULL UNIQUE,
			order_name TEXT NOT NULL,
			suspect_id TEXT NOT NULL,
			suspect_code TEXT NOT NULL,
			review_task_id TEXT NOT NULL,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			address TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '待派修',
			handler TEXT,
			handler_phone TEXT,
			priority INTEGER NOT NULL DEFAULT 0,
			remark TEXT,
			assigned_time DATETIME,
			completed_at DATETIME,
			closed_at DATETIME,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS water_usage_curves (
			id TEXT PRIMARY KEY,
			curve_code TEXT NOT NULL UNIQUE,
			curve_name TEXT NOT NULL,
			meter_code TEXT NOT NULL,
			meter_name TEXT NOT NULL,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			risk_level TEXT NOT NULL DEFAULT '低',
			avg_consumption REAL NOT NULL DEFAULT 0,
			max_consumption REAL NOT NULL DEFAULT 0,
			min_consumption REAL NOT NULL DEFAULT 0,
			peak_hour INTEGER NOT NULL DEFAULT 0,
			data_points INTEGER NOT NULL DEFAULT 0,
			curve_type TEXT NOT NULL,
			conclusion TEXT,
			conclusion_time DATETIME,
			updated_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS close_conclusions (
			id TEXT PRIMARY KEY,
			batch_code TEXT NOT NULL,
			batch_name TEXT NOT NULL,
			suspect_id TEXT NOT NULL,
			suspect_code TEXT NOT NULL,
			review_task_id TEXT NOT NULL,
			order_id TEXT,
			area_code TEXT NOT NULL,
			area_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '待处理',
			conclusion TEXT NOT NULL,
			reason TEXT,
			recovery_rate REAL NOT NULL DEFAULT 0,
			is_second_review INTEGER NOT NULL DEFAULT 0,
			second_review_remark TEXT,
			approved_by TEXT,
			approved_at DATETIME,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id TEXT PRIMARY KEY,
			entity_type TEXT NOT NULL,
			entity_id TEXT NOT NULL,
			action TEXT NOT NULL,
			operator TEXT NOT NULL,
			changes TEXT NOT NULL,
			remark TEXT,
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS rule_configs (
			id TEXT PRIMARY KEY,
			rule_code TEXT NOT NULL UNIQUE,
			rule_name TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			params TEXT NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_meter_readings_area ON meter_readings(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_meter_readings_status ON meter_readings(status)`,
		`CREATE INDEX IF NOT EXISTS idx_meter_readings_time ON meter_readings(reading_time)`,
		`CREATE INDEX IF NOT EXISTS idx_area_pipelines_area ON area_pipelines(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_leakage_suspects_area ON leakage_suspects(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_leakage_suspects_level ON leakage_suspects(level)`,
		`CREATE INDEX IF NOT EXISTS idx_leakage_suspects_status ON leakage_suspects(status)`,
		`CREATE INDEX IF NOT EXISTS idx_review_tasks_area ON review_tasks(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_review_tasks_status ON review_tasks(status)`,
		`CREATE INDEX IF NOT EXISTS idx_review_tasks_handler ON review_tasks(handler)`,
		`CREATE INDEX IF NOT EXISTS idx_repair_orders_area ON repair_orders(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_repair_orders_status ON repair_orders(status)`,
		`CREATE INDEX IF NOT EXISTS idx_water_usage_curves_area ON water_usage_curves(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_close_conclusions_area ON close_conclusions(area_code)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(entity_type, entity_id)`,
	}

	for _, migration := range migrations {
		_, err := DB.Exec(migration)
		if err != nil {
			log.Printf("Migration error: %v", err)
			return err
		}
	}

	log.Println("Database migrations completed successfully")
	return nil
}
