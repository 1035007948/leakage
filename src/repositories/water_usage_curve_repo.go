package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type WaterUsageCurveRepository struct{}

func NewWaterUsageCurveRepository() *WaterUsageCurveRepository {
	return &WaterUsageCurveRepository{}
}

func (r *WaterUsageCurveRepository) scan(row *sql.Row) (*models.WaterUsageCurve, error) {
	var c models.WaterUsageCurve
	var conclusion sql.NullString
	var conclusionTime sql.NullString
	err := row.Scan(
		&c.ID, &c.CurveCode, &c.CurveName, &c.MeterCode, &c.MeterName,
		&c.AreaCode, &c.AreaName, &c.RiskLevel, &c.AvgConsumption,
		&c.MaxConsumption, &c.MinConsumption, &c.PeakHour, &c.DataPoints,
		&c.CurveType, &conclusion, &conclusionTime, &c.UpdatedAt, &c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if conclusion.Valid {
		c.Conclusion = conclusion.String
	}
	if conclusionTime.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", conclusionTime.String)
		c.ConclusionTime = &t
	}
	return &c, nil
}

func (r *WaterUsageCurveRepository) scanMulti(rows *sql.Rows) ([]*models.WaterUsageCurve, error) {
	var results []*models.WaterUsageCurve
	for rows.Next() {
		var c models.WaterUsageCurve
		var conclusion sql.NullString
		var conclusionTime sql.NullString
		err := rows.Scan(
			&c.ID, &c.CurveCode, &c.CurveName, &c.MeterCode, &c.MeterName,
			&c.AreaCode, &c.AreaName, &c.RiskLevel, &c.AvgConsumption,
			&c.MaxConsumption, &c.MinConsumption, &c.PeakHour, &c.DataPoints,
			&c.CurveType, &conclusion, &conclusionTime, &c.UpdatedAt, &c.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if conclusion.Valid {
			c.Conclusion = conclusion.String
		}
		if conclusionTime.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", conclusionTime.String)
			c.ConclusionTime = &t
		}
		results = append(results, &c)
	}
	return results, nil
}

func (r *WaterUsageCurveRepository) Create(c *models.WaterUsageCurve) error {
	query := `INSERT INTO water_usage_curves (id, curve_code, curve_name, meter_code, meter_name,
		area_code, area_name, risk_level, avg_consumption, max_consumption, min_consumption,
		peak_hour, data_points, curve_type, conclusion, conclusion_time, updated_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	var conclusion, conclusionTime interface{}
	if c.Conclusion != "" {
		conclusion = c.Conclusion
	}
	if c.ConclusionTime != nil {
		conclusionTime = c.ConclusionTime
	}
	_, err := database.DB.Exec(query, c.ID, c.CurveCode, c.CurveName, c.MeterCode, c.MeterName,
		c.AreaCode, c.AreaName, c.RiskLevel, c.AvgConsumption, c.MaxConsumption, c.MinConsumption,
		c.PeakHour, c.DataPoints, c.CurveType, conclusion, conclusionTime, c.UpdatedAt, c.CreatedAt)
	return err
}

func (r *WaterUsageCurveRepository) Update(c *models.WaterUsageCurve) error {
	query := `UPDATE water_usage_curves SET curve_name = ?, risk_level = ?,
		avg_consumption = ?, max_consumption = ?, min_consumption = ?,
		peak_hour = ?, data_points = ?, curve_type = ?, conclusion = ?,
		conclusion_time = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, c.CurveName, c.RiskLevel, c.AvgConsumption,
		c.MaxConsumption, c.MinConsumption, c.PeakHour, c.DataPoints, c.CurveType,
		c.Conclusion, c.ConclusionTime, c.UpdatedAt, c.ID)
	return err
}

func (r *WaterUsageCurveRepository) FindByID(id string) (*models.WaterUsageCurve, error) {
	query := `SELECT id, curve_code, curve_name, meter_code, meter_name, area_code, area_name,
		risk_level, avg_consumption, max_consumption, min_consumption, peak_hour,
		data_points, curve_type, conclusion, conclusion_time, updated_at, created_at
		FROM water_usage_curves WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *WaterUsageCurveRepository) FindByMeterCode(meterCode string) ([]*models.WaterUsageCurve, error) {
	query := `SELECT id, curve_code, curve_name, meter_code, meter_name, area_code, area_name,
		risk_level, avg_consumption, max_consumption, min_consumption, peak_hour,
		data_points, curve_type, conclusion, conclusion_time, updated_at, created_at
		FROM water_usage_curves WHERE meter_code = ? ORDER BY created_at DESC`
	rows, err := database.DB.Query(query, meterCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}

func (r *WaterUsageCurveRepository) List(filter map[string]any) ([]*models.WaterUsageCurve, int64, error) {
	baseQuery := `FROM water_usage_curves WHERE 1=1`
	args := []interface{}{}

	if areaCode, ok := filter["area_code"].(string); ok && areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if riskLevel, ok := filter["risk_level"].(string); ok && riskLevel != "" {
		baseQuery += " AND risk_level = ?"
		args = append(args, riskLevel)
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
	selectQuery := `SELECT id, curve_code, curve_name, meter_code, meter_name, area_code, area_name,
		risk_level, avg_consumption, max_consumption, min_consumption, peak_hour,
		data_points, curve_type, conclusion, conclusion_time, updated_at, created_at ` +
		baseQuery + " ORDER BY risk_level DESC, avg_consumption DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result, err := r.scanMulti(rows)
	return result, total, err
}

func (r *WaterUsageCurveRepository) UpdateConclusion(id, conclusion string) error {
	now := time.Now()
	query := `UPDATE water_usage_curves SET conclusion = ?, conclusion_time = ?,
		updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, conclusion, now, now, id)
	return err
}

func (r *WaterUsageCurveRepository) GetHighRiskCurves(areaCode string) ([]*models.WaterUsageCurve, error) {
	query := `SELECT id, curve_code, curve_name, meter_code, meter_name, area_code, area_name,
		risk_level, avg_consumption, max_consumption, min_consumption, peak_hour,
		data_points, curve_type, conclusion, conclusion_time, updated_at, created_at
		FROM water_usage_curves WHERE risk_level IN ('高', '严重')`
	args := []interface{}{}
	if areaCode != "" {
		query += " AND area_code = ?"
		args = append(args, areaCode)
	}
	query += " ORDER BY avg_consumption DESC"
	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}
