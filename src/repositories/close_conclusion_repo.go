package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type CloseConclusionRepository struct{}

func NewCloseConclusionRepository() *CloseConclusionRepository {
	return &CloseConclusionRepository{}
}

func (r *CloseConclusionRepository) scan(row *sql.Row) (*models.CloseConclusion, error) {
	var c models.CloseConclusion
	var reason, approvedBy, secondReviewRemark sql.NullString
	var approvedAt sql.NullString
	err := row.Scan(
		&c.ID, &c.BatchCode, &c.BatchName, &c.SuspectID, &c.SuspectCode,
		&c.ReviewTaskID, &c.OrderID, &c.AreaCode, &c.AreaName, &c.Status,
		&c.Conclusion, &reason, &c.RecoveryRate, &c.IsSecondReview,
		&secondReviewRemark, &approvedBy, &approvedAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if reason.Valid {
		c.Reason = reason.String
	}
	if secondReviewRemark.Valid {
		c.SecondReviewRemark = secondReviewRemark.String
	}
	if approvedBy.Valid {
		c.ApprovedBy = approvedBy.String
	}
	if approvedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
		c.ApprovedAt = &t
	}
	return &c, nil
}

func (r *CloseConclusionRepository) scanMulti(rows *sql.Rows) ([]*models.CloseConclusion, error) {
	var results []*models.CloseConclusion
	for rows.Next() {
		var c models.CloseConclusion
		var reason, approvedBy, secondReviewRemark sql.NullString
		var approvedAt sql.NullString
		err := rows.Scan(
			&c.ID, &c.BatchCode, &c.BatchName, &c.SuspectID, &c.SuspectCode,
			&c.ReviewTaskID, &c.OrderID, &c.AreaCode, &c.AreaName, &c.Status,
			&c.Conclusion, &reason, &c.RecoveryRate, &c.IsSecondReview,
			&secondReviewRemark, &approvedBy, &approvedAt, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if reason.Valid {
			c.Reason = reason.String
		}
		if secondReviewRemark.Valid {
			c.SecondReviewRemark = secondReviewRemark.String
		}
		if approvedBy.Valid {
			c.ApprovedBy = approvedBy.String
		}
		if approvedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
			c.ApprovedAt = &t
		}
		results = append(results, &c)
	}
	return results, nil
}

func (r *CloseConclusionRepository) Create(c *models.CloseConclusion) error {
	query := `INSERT INTO close_conclusions (id, batch_code, batch_name, suspect_id, suspect_code,
		review_task_id, order_id, area_code, area_name, status, conclusion, reason,
		recovery_rate, is_second_review, second_review_remark, approved_by, approved_at,
		created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	var orderID, approvedBy, approvedAt interface{}
	if c.OrderID != "" {
		orderID = c.OrderID
	}
	if c.ApprovedBy != "" {
		approvedBy = c.ApprovedBy
	}
	if c.ApprovedAt != nil {
		approvedAt = c.ApprovedAt
	}
	_, err := database.DB.Exec(query, c.ID, c.BatchCode, c.BatchName, c.SuspectID, c.SuspectCode,
		c.ReviewTaskID, orderID, c.AreaCode, c.AreaName, c.Status, c.Conclusion, c.Reason,
		c.RecoveryRate, c.IsSecondReview, c.SecondReviewRemark, approvedBy, approvedAt,
		c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *CloseConclusionRepository) Update(c *models.CloseConclusion) error {
	query := `UPDATE close_conclusions SET batch_name = ?, status = ?, conclusion = ?,
		reason = ?, recovery_rate = ?, is_second_review = ?, second_review_remark = ?,
		approved_by = ?, approved_at = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, c.BatchName, c.Status, c.Conclusion, c.Reason,
		c.RecoveryRate, c.IsSecondReview, c.SecondReviewRemark, c.ApprovedBy, c.ApprovedAt,
		c.UpdatedAt, c.ID)
	return err
}

func (r *CloseConclusionRepository) FindByID(id string) (*models.CloseConclusion, error) {
	query := `SELECT id, batch_code, batch_name, suspect_id, suspect_code, review_task_id,
		order_id, area_code, area_name, status, conclusion, reason, recovery_rate,
		is_second_review, second_review_remark, approved_by, approved_at, created_at, updated_at
		FROM close_conclusions WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *CloseConclusionRepository) List(filter map[string]any) ([]*models.CloseConclusion, int64, error) {
	baseQuery := `FROM close_conclusions WHERE 1=1`
	args := []interface{}{}

	if areaCode, ok := filter["area_code"].(string); ok && areaCode != "" {
		baseQuery += " AND area_code = ?"
		args = append(args, areaCode)
	}
	if status, ok := filter["status"].(string); ok && status != "" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}
	if batchCode, ok := filter["batch_code"].(string); ok && batchCode != "" {
		baseQuery += " AND batch_code = ?"
		args = append(args, batchCode)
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
	selectQuery := `SELECT id, batch_code, batch_name, suspect_id, suspect_code, review_task_id,
		order_id, area_code, area_name, status, conclusion, reason, recovery_rate,
		is_second_review, second_review_remark, approved_by, approved_at, created_at, updated_at ` +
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

func (r *CloseConclusionRepository) UpdateStatus(id string, status models.CloseConclusionStatus, approvedBy string) error {
	now := time.Now()
	query := `UPDATE close_conclusions SET status = ?, approved_by = ?, approved_at = ?,
		updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, status, approvedBy, now, now, id)
	return err
}

func (r *CloseConclusionRepository) CreateSecondReview(id, remark string) error {
	now := time.Now()
	query := `UPDATE close_conclusions SET is_second_review = 1, second_review_remark = ?,
		status = '待处理', updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, remark, now, id)
	return err
}

func (r *CloseConclusionRepository) GetBySuspectID(suspectID string) ([]*models.CloseConclusion, error) {
	query := `SELECT id, batch_code, batch_name, suspect_id, suspect_code, review_task_id,
		order_id, area_code, area_name, status, conclusion, reason, recovery_rate,
		is_second_review, second_review_remark, approved_by, approved_at, created_at, updated_at
		FROM close_conclusions WHERE suspect_id = ? ORDER BY created_at DESC`
	rows, err := database.DB.Query(query, suspectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}
