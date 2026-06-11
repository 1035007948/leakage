package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type MeterReadingRepository struct{}

func NewMeterReadingRepository() *MeterReadingRepository {
	return &MeterReadingRepository{}
}

func (r *MeterReadingRepository) toMap(m *models.MeterReading) map[string]any {
	return map[string]any{
		"id":                m.ID,
		"meter_code":        m.MeterCode,
		"meter_name":        m.MeterName,
		"area_code":         m.AreaCode,
		"area_name":         m.AreaName,
		"reading":           m.Reading,
		"prev_reading":      m.PrevReading,
		"consumption":       m.Consumption,
		"status":            m.Status,
		"is_suspicious":     m.IsSuspicious,
		"suspicious_reason": m.SuspiciousReason,
		"reading_time":      m.ReadingTime.Format("2006-01-02 15:04:05"),
		"updated_at":        m.UpdatedAt.Format("2006-01-02 15:04:05"),
		"created_at":         m.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (r *MeterReadingRepository) scan(row *sql.Row) (*models.MeterReading, error) {
	var m models.MeterReading
	var suspiciousReason sql.NullString
	err := row.Scan(
		&m.ID, &m.MeterCode, &m.MeterName, &m.AreaCode, &m.AreaName,
		&m.Reading, &m.PrevReading, &m.Consumption, &m.Status,
		&m.IsSuspicious, &suspiciousReason, &m.ReadingTime,
		&m.UpdatedAt, &m.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if suspiciousReason.Valid {
		m.SuspiciousReason = suspiciousReason.String
	}
	return &m, nil
}

func (r *MeterReadingRepository) scanMulti(rows *sql.Rows) ([]*models.MeterReading, error) {
	var results []*models.MeterReading
	for rows.Next() {
		var m models.MeterReading
		var suspiciousReason sql.NullString
		err := rows.Scan(
			&m.ID, &m.MeterCode, &m.MeterName, &m.AreaCode, &m.AreaName,
			&m.Reading, &m.PrevReading, &m.Consumption, &m.Status,
			&m.IsSuspicious, &suspiciousReason, &m.ReadingTime,
			&m.UpdatedAt, &m.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if suspiciousReason.Valid {
			m.SuspiciousReason = suspiciousReason.String
		}
		results = append(results, &m)
	}
	return results, nil
}

func (r *MeterReadingRepository) Create(m *models.MeterReading) error {
	query := `INSERT INTO meter_readings (id, meter_code, meter_name, area_code, area_name,
		reading, prev_reading, consumption, status, is_suspicious, suspicious_reason,
		reading_time, updated_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := database.DB.Exec(query, m.ID, m.MeterCode, m.MeterName, m.AreaCode, m.AreaName,
		m.Reading, m.PrevReading, m.Consumption, m.Status, m.IsSuspicious, m.SuspiciousReason,
		m.ReadingTime, m.UpdatedAt, m.CreatedAt)
	return err
}

func (r *MeterReadingRepository) Update(m *models.MeterReading) error {
	query := `UPDATE meter_readings SET reading = ?, prev_reading = ?, consumption = ?,
		status = ?, is_suspicious = ?, suspicious_reason = ?, reading_time = ?, updated_at = ?
		WHERE id = ?`
	_, err := database.DB.Exec(query, m.Reading, m.PrevReading, m.Consumption,
		m.Status, m.IsSuspicious, m.SuspiciousReason, m.ReadingTime, m.UpdatedAt, m.ID)
	return err
}

func (r *MeterReadingRepository) FindByID(id string) (*models.MeterReading, error) {
	query := `SELECT id, meter_code, meter_name, area_code, area_name, reading, prev_reading,
		consumption, status, is_suspicious, suspicious_reason, reading_time, updated_at, created_at
		FROM meter_readings WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *MeterReadingRepository) FindByMeterCode(meterCode string) (*models.MeterReading, error) {
	query := `SELECT id, meter_code, meter_name, area_code, area_name, reading, prev_reading,
		consumption, status, is_suspicious, suspicious_reason, reading_time, updated_at, created_at
		FROM meter_readings WHERE meter_code = ? ORDER BY reading_time DESC LIMIT 1`
	return r.scan(database.DB.QueryRow(query, meterCode))
}

func (r *MeterReadingRepository) List(filter map[string]any) ([]*models.MeterReading, int64, error) {
	baseQuery := `FROM meter_readings WHERE 1=1`
	args := []interface{}{}

	if areaCode, ok := filter["area_code"].(string); ok && areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if status, ok := filter["status"].(string); ok && status != "" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}
	if isSuspicious, ok := filter["is_suspicious"].(bool); ok && isSuspicious {
		baseQuery += " AND is_suspicious = 1"
	}
	if startDate, ok := filter["start_date"].(string); ok && startDate != "" {
		baseQuery += " AND reading_time >= ?"
		args = append(args, startDate)
	}
	if endDate, ok := filter["end_date"].(string); ok && endDate != "" {
		baseQuery += " AND reading_time <= ?"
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
	selectQuery := `SELECT id, meter_code, meter_name, area_code, area_name, reading, prev_reading,
		consumption, status, is_suspicious, suspicious_reason, reading_time, updated_at, created_at ` +
		baseQuery + " ORDER BY reading_time DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result, err := r.scanMulti(rows)
	return result, total, err
}

func (r *MeterReadingRepository) UpdateStatus(id string, status models.MeterStatus) error {
	query := `UPDATE meter_readings SET status = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, status, time.Now(), id)
	return err
}

func (r *MeterReadingRepository) GetStatistics(areaCode string) (*models.Statistics, error) {
	stats := &models.Statistics{}

	baseQuery := ""
	args := []interface{}{}
	if areaCode != "" {
		baseQuery = " WHERE area_code = ?"
		args = append(args, areaCode)
	}

	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery, args...).Scan(&stats.TotalMeters)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '正常'", args...).Scan(&stats.NormalMeters)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND is_suspicious = 1", args...).Scan(&stats.SuspiciousMeters)

	return stats, nil
}
