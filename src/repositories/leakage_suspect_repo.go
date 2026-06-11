package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type LeakageSuspectRepository struct{}

func NewLeakageSuspectRepository() *LeakageSuspectRepository {
	return &LeakageSuspectRepository{}
}

func (r *LeakageSuspectRepository) scan(row *sql.Row) (*models.LeakageSuspect, error) {
	var s models.LeakageSuspect
	var handler, handlerPhone sql.NullString
	var assignedTime, completedTime sql.NullString
	err := row.Scan(
		&s.ID, &s.SuspectCode, &s.SuspectName, &s.MeterCode, &s.MeterName,
		&s.AreaCode, &s.AreaName, &s.Level, &s.Status, &handler, &handlerPhone,
		&s.IncreaseRate, &s.NightMinFlow, &s.AdjacentDiff, &s.SuspiciousScore,
		&assignedTime, &completedTime, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if handler.Valid {
		s.Handler = handler.String
	}
	if handlerPhone.Valid {
		s.HandlerPhone = handlerPhone.String
	}
	if assignedTime.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", assignedTime.String)
		s.AssignedTime = &t
	}
	if completedTime.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", completedTime.String)
		s.CompletedTime = &t
	}
	return &s, nil
}

func (r *LeakageSuspectRepository) scanMulti(rows *sql.Rows) ([]*models.LeakageSuspect, error) {
	var results []*models.LeakageSuspect
	for rows.Next() {
		var s models.LeakageSuspect
		var handler, handlerPhone sql.NullString
		var assignedTime, completedTime sql.NullString
		err := rows.Scan(
			&s.ID, &s.SuspectCode, &s.SuspectName, &s.MeterCode, &s.MeterName,
			&s.AreaCode, &s.AreaName, &s.Level, &s.Status, &handler, &handlerPhone,
			&s.IncreaseRate, &s.NightMinFlow, &s.AdjacentDiff, &s.SuspiciousScore,
			&assignedTime, &completedTime, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if handler.Valid {
			s.Handler = handler.String
		}
		if handlerPhone.Valid {
			s.HandlerPhone = handlerPhone.String
		}
		if assignedTime.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", assignedTime.String)
			s.AssignedTime = &t
		}
		if completedTime.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", completedTime.String)
			s.CompletedTime = &t
		}
		results = append(results, &s)
	}
	return results, nil
}

func (r *LeakageSuspectRepository) Create(s *models.LeakageSuspect) error {
	query := `INSERT INTO leakage_suspects (id, suspect_code, suspect_name, meter_code, meter_name,
		area_code, area_name, level, status, handler, handler_phone, increase_rate,
		night_min_flow, adjacent_diff, suspicious_score, assigned_time, completed_time,
		created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	var assignedTime, completedTime interface{}
	if s.AssignedTime != nil {
		assignedTime = s.AssignedTime
	}
	if s.CompletedTime != nil {
		completedTime = s.CompletedTime
	}
	_, err := database.DB.Exec(query, s.ID, s.SuspectCode, s.SuspectName, s.MeterCode, s.MeterName,
		s.AreaCode, s.AreaName, s.Level, s.Status, s.Handler, s.HandlerPhone,
		s.IncreaseRate, s.NightMinFlow, s.AdjacentDiff, s.SuspiciousScore,
		assignedTime, completedTime, s.CreatedAt, s.UpdatedAt)
	return err
}

func (r *LeakageSuspectRepository) Update(s *models.LeakageSuspect) error {
	query := `UPDATE leakage_suspects SET suspect_name = ?, level = ?, status = ?,
		handler = ?, handler_phone = ?, increase_rate = ?, night_min_flow = ?,
		adjacent_diff = ?, suspicious_score = ?, assigned_time = ?, completed_time = ?,
		updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, s.SuspectName, s.Level, s.Status,
		s.Handler, s.HandlerPhone, s.IncreaseRate, s.NightMinFlow, s.AdjacentDiff,
		s.SuspiciousScore, s.AssignedTime, s.CompletedTime, s.UpdatedAt, s.ID)
	return err
}

func (r *LeakageSuspectRepository) FindByID(id string) (*models.LeakageSuspect, error) {
	query := `SELECT id, suspect_code, suspect_name, meter_code, meter_name, area_code, area_name,
		level, status, handler, handler_phone, increase_rate, night_min_flow, adjacent_diff,
		suspicious_score, assigned_time, completed_time, created_at, updated_at
		FROM leakage_suspects WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *LeakageSuspectRepository) FindBySuspectCode(code string) (*models.LeakageSuspect, error) {
	query := `SELECT id, suspect_code, suspect_name, meter_code, meter_name, area_code, area_name,
		level, status, handler, handler_phone, increase_rate, night_min_flow, adjacent_diff,
		suspicious_score, assigned_time, completed_time, created_at, updated_at
		FROM leakage_suspects WHERE suspect_code = ?`
	return r.scan(database.DB.QueryRow(query, code))
}

func (r *LeakageSuspectRepository) List(filter map[string]any) ([]*models.LeakageSuspect, int64, error) {
	baseQuery := `FROM leakage_suspects WHERE 1=1`
	args := []interface{}{}

	if areaCode, ok := filter["area_code"].(string); ok && areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if level, ok := filter["level"].(string); ok && level != "" {
		baseQuery += " AND level = ?"
		args = append(args, level)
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
	selectQuery := `SELECT id, suspect_code, suspect_name, meter_code, meter_name, area_code, area_name,
		level, status, handler, handler_phone, increase_rate, night_min_flow, adjacent_diff,
		suspicious_score, assigned_time, completed_time, created_at, updated_at ` +
		baseQuery + " ORDER BY suspicious_score DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result, err := r.scanMulti(rows)
	return result, total, err
}

func (r *LeakageSuspectRepository) UpdateStatus(id string, status string) error {
	query := `UPDATE leakage_suspects SET status = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, status, time.Now(), id)
	return err
}

func (r *LeakageSuspectRepository) UpdateLevel(id string, level models.SuspectLevel) error {
	query := `UPDATE leakage_suspects SET level = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, level, time.Now(), id)
	return err
}

func (r *LeakageSuspectRepository) GetStatistics(areaCode string) (int, int, int, error) {
	var total, pending, highLevel int
	baseQuery := ""
	args := []interface{}{}
	if areaCode != "" {
		baseQuery = " WHERE area_code = ?"
		args = append(args, areaCode)
	}

	database.DB.QueryRow("SELECT COUNT(*)"+baseQuery, args...).Scan(&total)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '待复核'", args...).Scan(&pending)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND level IN ('高', '严重')", args...).Scan(&highLevel)

	return total, pending, highLevel, nil
}
