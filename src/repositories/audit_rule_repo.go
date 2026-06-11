package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type AuditLogRepository struct{}

func NewAuditLogRepository() *AuditLogRepository {
	return &AuditLogRepository{}
}

func (r *AuditLogRepository) scan(row *sql.Row) (*models.AuditLog, error) {
	var a models.AuditLog
	var remark sql.NullString
	err := row.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.Action, &a.Operator, &a.Changes, &remark, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	if remark.Valid {
		a.Remark = remark.String
	}
	return &a, nil
}

func (r *AuditLogRepository) scanMulti(rows *sql.Rows) ([]*models.AuditLog, error) {
	var results []*models.AuditLog
	for rows.Next() {
		var a models.AuditLog
		var remark sql.NullString
		err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.Action, &a.Operator, &a.Changes, &remark, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		if remark.Valid {
			a.Remark = remark.String
		}
		results = append(results, &a)
	}
	return results, nil
}

func (r *AuditLogRepository) Create(a *models.AuditLog) error {
	query := `INSERT INTO audit_logs (id, entity_type, entity_id, action, operator, changes, remark, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := database.DB.Exec(query, a.ID, a.EntityType, a.EntityID, a.Action, a.Operator, a.Changes, a.Remark, a.CreatedAt)
	return err
}

func (r *AuditLogRepository) List(filter map[string]any) ([]*models.AuditLog, int64, error) {
	baseQuery := `FROM audit_logs WHERE 1=1`
	args := []interface{}{}

	if entityType, ok := filter["entity_type"].(string); ok && entityType != "" {
		baseQuery += " AND entity_type = ?"
		args = append(args, entityType)
	}
	if entityID, ok := filter["entity_id"].(string); ok && entityID != "" {
		baseQuery += " AND entity_id = ?"
		args = append(args, entityID)
	}
	if action, ok := filter["action"].(string); ok && action != "" {
		baseQuery += " AND action = ?"
		args = append(args, action)
	}
	if startDate, ok := filter["start_date"].(string); ok && startDate != "" {
		baseQuery += " AND created_at >= ?"
		args = append(args, startDate)
	}
	if endDate, ok := filter["end_date"].(string); ok && endDate != "" {
		baseQuery += " AND created_at <= ?"
		args = append(args, endDate)
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	if err := database.DB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := 1
	pageSize := 20
	if p, ok := filter["page"].(int); ok && p > 0 {
		page = p
	}
	if ps, ok := filter["page_size"].(int); ok && ps > 0 {
		pageSize = ps
	}

	offset := (page - 1) * pageSize
	selectQuery := `SELECT id, entity_type, entity_id, action, operator, changes, remark, created_at ` +
		baseQuery + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result, err := r.scanMulti(rows)
	return result, total, err
}

func (r *AuditLogRepository) GetByEntity(entityType, entityID string) ([]*models.AuditLog, error) {
	query := `SELECT id, entity_type, entity_id, action, operator, changes, remark, created_at
		FROM audit_logs WHERE entity_type = ? AND entity_id = ? ORDER BY created_at DESC`
	rows, err := database.DB.Query(query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}

type RuleConfigRepository struct{}

func NewRuleConfigRepository() *RuleConfigRepository {
	return &RuleConfigRepository{}
}

func (r *RuleConfigRepository) scan(row *sql.Row) (*models.RuleConfig, error) {
	var cfg models.RuleConfig
	err := row.Scan(&cfg.ID, &cfg.RuleCode, &cfg.RuleName, &cfg.Enabled, &cfg.Params, &cfg.UpdatedAt)
	return &cfg, err
}

func (r *RuleConfigRepository) scanMulti(rows *sql.Rows) ([]*models.RuleConfig, error) {
	var results []*models.RuleConfig
	for rows.Next() {
		var cfg models.RuleConfig
		err := rows.Scan(&cfg.ID, &cfg.RuleCode, &cfg.RuleName, &cfg.Enabled, &cfg.Params, &cfg.UpdatedAt)
		if err != nil {
			return nil, err
		}
		results = append(results, &cfg)
	}
	return results, nil
}

func (r *RuleConfigRepository) Create(cfg *models.RuleConfig) error {
	query := `INSERT INTO rule_configs (id, rule_code, rule_name, enabled, params, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	_, err := database.DB.Exec(query, cfg.ID, cfg.RuleCode, cfg.RuleName, cfg.Enabled, cfg.Params, cfg.UpdatedAt)
	return err
}

func (r *RuleConfigRepository) Update(cfg *models.RuleConfig) error {
	query := `UPDATE rule_configs SET rule_name = ?, enabled = ?, params = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, cfg.RuleName, cfg.Enabled, cfg.Params, cfg.UpdatedAt, cfg.ID)
	return err
}

func (r *RuleConfigRepository) FindByID(id string) (*models.RuleConfig, error) {
	query := `SELECT id, rule_code, rule_name, enabled, params, updated_at FROM rule_configs WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *RuleConfigRepository) FindByCode(code string) (*models.RuleConfig, error) {
	query := `SELECT id, rule_code, rule_name, enabled, params, updated_at FROM rule_configs WHERE rule_code = ?`
	return r.scan(database.DB.QueryRow(query, code))
}

func (r *RuleConfigRepository) List() ([]*models.RuleConfig, error) {
	query := `SELECT id, rule_code, rule_name, enabled, params, updated_at FROM rule_configs ORDER BY rule_code`
	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}

func (r *RuleConfigRepository) UpdateEnabled(id string, enabled bool) error {
	query := `UPDATE rule_configs SET enabled = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, enabled, time.Now(), id)
	return err
}

func (r *RuleConfigRepository) UpdateParams(id, params string) error {
	query := `UPDATE rule_configs SET params = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, params, time.Now(), id)
	return err
}
