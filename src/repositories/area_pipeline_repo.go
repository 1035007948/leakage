package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type AreaPipelineRepository struct{}

func NewAreaPipelineRepository() *AreaPipelineRepository {
	return &AreaPipelineRepository{}
}

func (r *AreaPipelineRepository) scan(row *sql.Row) (*models.AreaPipeline, error) {
	var p models.AreaPipeline
	err := row.Scan(
		&p.ID, &p.PipelineCode, &p.PipelineName, &p.AreaCode, &p.AreaName,
		&p.Status, &p.Length, &p.Material, &p.InstalledDate,
		&p.UpdatedAt, &p.CreatedAt,
	)
	return &p, err
}

func (r *AreaPipelineRepository) scanMulti(rows *sql.Rows) ([]*models.AreaPipeline, error) {
	var results []*models.AreaPipeline
	for rows.Next() {
		var p models.AreaPipeline
		err := rows.Scan(
			&p.ID, &p.PipelineCode, &p.PipelineName, &p.AreaCode, &p.AreaName,
			&p.Status, &p.Length, &p.Material, &p.InstalledDate,
			&p.UpdatedAt, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, &p)
	}
	return results, nil
}

func (r *AreaPipelineRepository) Create(p *models.AreaPipeline) error {
	query := `INSERT INTO area_pipelines (id, pipeline_code, pipeline_name, area_code, area_name,
		status, length, material, installed_date, updated_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := database.DB.Exec(query, p.ID, p.PipelineCode, p.PipelineName, p.AreaCode, p.AreaName,
		p.Status, p.Length, p.Material, p.InstalledDate, p.UpdatedAt, p.CreatedAt)
	return err
}

func (r *AreaPipelineRepository) CreateBatch(pipelines []*models.AreaPipeline) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO area_pipelines (id, pipeline_code, pipeline_name, area_code, area_name,
		status, length, material, installed_date, updated_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range pipelines {
		_, err = stmt.Exec(p.ID, p.PipelineCode, p.PipelineName, p.AreaCode, p.AreaName,
			p.Status, p.Length, p.Material, p.InstalledDate, p.UpdatedAt, p.CreatedAt)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *AreaPipelineRepository) Update(p *models.AreaPipeline) error {
	query := `UPDATE area_pipelines SET pipeline_name = ?, status = ?, length = ?,
		material = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, p.PipelineName, p.Status, p.Length, p.Material, p.UpdatedAt, p.ID)
	return err
}

func (r *AreaPipelineRepository) FindByID(id string) (*models.AreaPipeline, error) {
	query := `SELECT id, pipeline_code, pipeline_name, area_code, area_name, status,
		length, material, installed_date, updated_at, created_at
		FROM area_pipelines WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *AreaPipelineRepository) FindByPipelineCode(code string) (*models.AreaPipeline, error) {
	query := `SELECT id, pipeline_code, pipeline_name, area_code, area_name, status,
		length, material, installed_date, updated_at, created_at
		FROM area_pipelines WHERE pipeline_code = ?`
	return r.scan(database.DB.QueryRow(query, code))
}

func (r *AreaPipelineRepository) List(filter map[string]any) ([]*models.AreaPipeline, int64, error) {
	baseQuery := `FROM area_pipelines WHERE 1=1`
	args := []interface{}{}

	if areaCode, ok := filter["area_code"].(string); ok && areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if status, ok := filter["status"].(string); ok && status != "" {
		baseQuery += " AND status = ?"
		args = append(args, status)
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
	selectQuery := `SELECT id, pipeline_code, pipeline_name, area_code, area_name, status,
		length, material, installed_date, updated_at, created_at ` +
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

func (r *AreaPipelineRepository) UpdateStatus(id string, status models.PipelineStatus) error {
	query := `UPDATE area_pipelines SET status = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, status, time.Now(), id)
	return err
}

func (r *AreaPipelineRepository) GetStatistics(areaCode string) (int, int, error) {
	var total, active int
	baseQuery := ""
	args := []interface{}{}
	if areaCode != "" {
		baseQuery = " WHERE area_code = ?"
		args = append(args, areaCode)
	}

	database.DB.QueryRow("SELECT COUNT(*)"+baseQuery, args...).Scan(&total)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '正常'", args...).Scan(&active)

	return total, active, nil
}
