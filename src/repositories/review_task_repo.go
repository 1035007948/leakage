package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type ReviewTaskRepository struct{}

func NewReviewTaskRepository() *ReviewTaskRepository {
	return &ReviewTaskRepository{}
}

func (r *ReviewTaskRepository) scan(row *sql.Row) (*models.ReviewTask, error) {
	var t models.ReviewTask
	var remark, reviewResult sql.NullString
	var completedAt sql.NullString
	err := row.Scan(
		&t.ID, &t.TaskCode, &t.TaskName, &t.SuspectID, &t.SuspectCode,
		&t.AreaCode, &t.AreaName, &t.Handler, &t.WindowStart, &t.WindowEnd,
		&t.Status, &t.Priority, &t.OverdueLevel, &remark, &reviewResult,
		&completedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if remark.Valid {
		t.Remark = remark.String
	}
	if reviewResult.Valid {
		t.ReviewResult = reviewResult.String
	}
	if completedAt.Valid {
		tm, _ := time.Parse("2006-01-02 15:04:05", completedAt.String)
		t.CompletedAt = &tm
	}
	return &t, nil
}

func (r *ReviewTaskRepository) scanMulti(rows *sql.Rows) ([]*models.ReviewTask, error) {
	var results []*models.ReviewTask
	for rows.Next() {
		var t models.ReviewTask
		var remark, reviewResult sql.NullString
		var completedAt sql.NullString
		err := rows.Scan(
			&t.ID, &t.TaskCode, &t.TaskName, &t.SuspectID, &t.SuspectCode,
			&t.AreaCode, &t.AreaName, &t.Handler, &t.WindowStart, &t.WindowEnd,
			&t.Status, &t.Priority, &t.OverdueLevel, &remark, &reviewResult,
			&completedAt, &t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if remark.Valid {
			t.Remark = remark.String
		}
		if reviewResult.Valid {
			t.ReviewResult = reviewResult.String
		}
		if completedAt.Valid {
			tm, _ := time.Parse("2006-01-02 15:04:05", completedAt.String)
			t.CompletedAt = &tm
		}
		results = append(results, &t)
	}
	return results, nil
}

func (r *ReviewTaskRepository) Create(t *models.ReviewTask) error {
	query := `INSERT INTO review_tasks (id, task_code, task_name, suspect_id, suspect_code,
		area_code, area_name, handler, window_start, window_end, status, priority,
		overdue_level, remark, review_result, completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	var completedAt interface{}
	if t.CompletedAt != nil {
		completedAt = t.CompletedAt
	}
	_, err := database.DB.Exec(query, t.ID, t.TaskCode, t.TaskName, t.SuspectID, t.SuspectCode,
		t.AreaCode, t.AreaName, t.Handler, t.WindowStart, t.WindowEnd, t.Status,
		t.Priority, t.OverdueLevel, t.Remark, t.ReviewResult, completedAt,
		t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *ReviewTaskRepository) Update(t *models.ReviewTask) error {
	query := `UPDATE review_tasks SET task_name = ?, handler = ?, window_start = ?,
		window_end = ?, status = ?, priority = ?, overdue_level = ?, remark = ?,
		review_result = ?, completed_at = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, t.TaskName, t.Handler, t.WindowStart, t.WindowEnd,
		t.Status, t.Priority, t.OverdueLevel, t.Remark, t.ReviewResult, t.CompletedAt,
		t.UpdatedAt, t.ID)
	return err
}

func (r *ReviewTaskRepository) FindByID(id string) (*models.ReviewTask, error) {
	query := `SELECT id, task_code, task_name, suspect_id, suspect_code, area_code, area_name,
		handler, window_start, window_end, status, priority, overdue_level, remark,
		review_result, completed_at, created_at, updated_at
		FROM review_tasks WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *ReviewTaskRepository) List(filter map[string]any) ([]*models.ReviewTask, int64, error) {
	baseQuery := `FROM review_tasks WHERE 1=1`
	args := []interface{}{}

	if areaCode, ok := filter["area_code"].(string); ok && areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if status, ok := filter["status"].(string); ok && status != "" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}
	if handler, ok := filter["handler"].(string); ok && handler != "" {
		baseQuery += " AND handler = ?"
		args = append(args, handler)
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
	selectQuery := `SELECT id, task_code, task_name, suspect_id, suspect_code, area_code, area_name,
		handler, window_start, window_end, status, priority, overdue_level, remark,
		review_result, completed_at, created_at, updated_at ` +
		baseQuery + " ORDER BY priority DESC, window_end ASC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result, err := r.scanMulti(rows)
	return result, total, err
}

func (r *ReviewTaskRepository) UpdateStatus(id string, status models.ReviewTaskStatus, remark string) error {
	query := `UPDATE review_tasks SET status = ?, remark = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, status, remark, time.Now(), id)
	return err
}

func (r *ReviewTaskRepository) MarkCompleted(id string, result string) error {
	now := time.Now()
	query := `UPDATE review_tasks SET status = '已完成', review_result = ?,
		completed_at = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, result, now, now, id)
	return err
}

func (r *ReviewTaskRepository) FindOverdueTasks() ([]*models.ReviewTask, error) {
	now := time.Now()
	query := `SELECT id, task_code, task_name, suspect_id, suspect_code, area_code, area_name,
		handler, window_start, window_end, status, priority, overdue_level, remark,
		review_result, completed_at, created_at, updated_at
		FROM review_tasks
		WHERE status IN ('待复核', '已指派', '复核中') AND window_end < ?
		ORDER BY overdue_level DESC, priority DESC`
	rows, err := database.DB.Query(query, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}

func (r *ReviewTaskRepository) AggregateByArea(areaCode, startDate, endDate string) (map[string]int, error) {
	result := make(map[string]int)
	baseQuery := `SELECT area_name, COUNT(*) FROM review_tasks WHERE 1=1`
	args := []interface{}{}

	if areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if startDate != "" {
		baseQuery += " AND created_at >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		baseQuery += " AND created_at <= ?"
		args = append(args, endDate)
	}

	baseQuery += " GROUP BY area_name"
	rows, err := database.DB.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var areaName string
		var count int
		if err := rows.Scan(&areaName, &count); err != nil {
			return nil, err
		}
		result[areaName] = count
	}
	return result, nil
}

func (r *ReviewTaskRepository) GetStatistics(areaCode string) (int, int, float64, error) {
	var total, overdue int
	var completed int
	baseQuery := ""
	args := []interface{}{}
	if areaCode != "" {
		baseQuery = " WHERE area_code = ?"
		args = append(args, areaCode)
	}

	database.DB.QueryRow("SELECT COUNT(*)"+baseQuery, args...).Scan(&total)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '已超时'", args...).Scan(&overdue)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '已完成'", args...).Scan(&completed)

	rate := 0.0
	if total > 0 {
		rate = float64(completed) / float64(total) * 100
	}

	return total, overdue, rate, nil
}
