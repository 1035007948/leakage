package repositories

import (
	"database/sql"
	"leakage-api/src/database"
	"leakage-api/src/models"
	"time"
)

type RepairOrderRepository struct{}

func NewRepairOrderRepository() *RepairOrderRepository {
	return &RepairOrderRepository{}
}

func (r *RepairOrderRepository) scan(row *sql.Row) (*models.RepairOrder, error) {
	var o models.RepairOrder
	var handler, handlerPhone, remark sql.NullString
	var assignedTime, completedAt, closedAt sql.NullString
	err := row.Scan(
		&o.ID, &o.OrderCode, &o.OrderName, &o.SuspectID, &o.SuspectCode,
		&o.ReviewTaskID, &o.AreaCode, &o.AreaName, &o.Address, &o.Status,
		&o.Handler, &o.HandlerPhone, &o.Priority, &remark,
		&assignedTime, &completedAt, &closedAt, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if handler.Valid {
		o.Handler = handler.String
	}
	if handlerPhone.Valid {
		o.HandlerPhone = handlerPhone.String
	}
	if remark.Valid {
		o.Remark = remark.String
	}
	if assignedTime.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", assignedTime.String)
		o.AssignedTime = &t
	}
	if completedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", completedAt.String)
		o.CompletedAt = &t
	}
	if closedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", closedAt.String)
		o.ClosedAt = &t
	}
	return &o, nil
}

func (r *RepairOrderRepository) scanMulti(rows *sql.Rows) ([]*models.RepairOrder, error) {
	var results []*models.RepairOrder
	for rows.Next() {
		var o models.RepairOrder
		var handler, handlerPhone, remark sql.NullString
		var assignedTime, completedAt, closedAt sql.NullString
		err := rows.Scan(
			&o.ID, &o.OrderCode, &o.OrderName, &o.SuspectID, &o.SuspectCode,
			&o.ReviewTaskID, &o.AreaCode, &o.AreaName, &o.Address, &o.Status,
			&o.Handler, &o.HandlerPhone, &o.Priority, &remark,
			&assignedTime, &completedAt, &closedAt, &o.CreatedAt, &o.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if handler.Valid {
			o.Handler = handler.String
		}
		if handlerPhone.Valid {
			o.HandlerPhone = handlerPhone.String
		}
		if remark.Valid {
			o.Remark = remark.String
		}
		if assignedTime.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", assignedTime.String)
			o.AssignedTime = &t
		}
		if completedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", completedAt.String)
			o.CompletedAt = &t
		}
		if closedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", closedAt.String)
			o.ClosedAt = &t
		}
		results = append(results, &o)
	}
	return results, nil
}

func (r *RepairOrderRepository) Create(o *models.RepairOrder) error {
	query := `INSERT INTO repair_orders (id, order_code, order_name, suspect_id, suspect_code,
		review_task_id, area_code, area_name, address, status, handler, handler_phone,
		priority, remark, assigned_time, completed_at, closed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	var assignedTime, completedAt, closedAt interface{}
	if o.AssignedTime != nil {
		assignedTime = o.AssignedTime
	}
	if o.CompletedAt != nil {
		completedAt = o.CompletedAt
	}
	if o.ClosedAt != nil {
		closedAt = o.ClosedAt
	}
	_, err := database.DB.Exec(query, o.ID, o.OrderCode, o.OrderName, o.SuspectID, o.SuspectCode,
		o.ReviewTaskID, o.AreaCode, o.AreaName, o.Address, o.Status, o.Handler, o.HandlerPhone,
		o.Priority, o.Remark, assignedTime, completedAt, closedAt, o.CreatedAt, o.UpdatedAt)
	return err
}

func (r *RepairOrderRepository) Update(o *models.RepairOrder) error {
	query := `UPDATE repair_orders SET order_name = ?, address = ?, status = ?,
		handler = ?, handler_phone = ?, priority = ?, remark = ?,
		assigned_time = ?, completed_at = ?, closed_at = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, o.OrderName, o.Address, o.Status, o.Handler,
		o.HandlerPhone, o.Priority, o.Remark, o.AssignedTime, o.CompletedAt, o.ClosedAt,
		o.UpdatedAt, o.ID)
	return err
}

func (r *RepairOrderRepository) FindByID(id string) (*models.RepairOrder, error) {
	query := `SELECT id, order_code, order_name, suspect_id, suspect_code, review_task_id,
		area_code, area_name, address, status, handler, handler_phone, priority, remark,
		assigned_time, completed_at, closed_at, created_at, updated_at
		FROM repair_orders WHERE id = ?`
	return r.scan(database.DB.QueryRow(query, id))
}

func (r *RepairOrderRepository) List(filter map[string]any) ([]*models.RepairOrder, int64, error) {
	baseQuery := `FROM repair_orders WHERE 1=1`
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
	selectQuery := `SELECT id, order_code, order_name, suspect_id, suspect_code, review_task_id,
		area_code, area_name, address, status, handler, handler_phone, priority, remark,
		assigned_time, completed_at, closed_at, created_at, updated_at ` +
		baseQuery + " ORDER BY priority DESC, created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result, err := r.scanMulti(rows)
	return result, total, err
}

func (r *RepairOrderRepository) UpdateStatus(id string, status models.RepairOrderStatus) error {
	query := `UPDATE repair_orders SET status = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.Exec(query, status, time.Now(), id)
	return err
}

func (r *RepairOrderRepository) GetHistory(suspectID string) ([]*models.RepairOrder, error) {
	query := `SELECT id, order_code, order_name, suspect_id, suspect_code, review_task_id,
		area_code, area_name, address, status, handler, handler_phone, priority, remark,
		assigned_time, completed_at, closed_at, created_at, updated_at
		FROM repair_orders WHERE suspect_id = ? ORDER BY created_at DESC`
	rows, err := database.DB.Query(query, suspectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMulti(rows)
}

func (r *RepairOrderRepository) GetStatistics(areaCode string) (int, int, int, float64, error) {
	var total, pending, completed int
	var recoveryRate float64
	baseQuery := ""
	args := []interface{}{}
	if areaCode != "" {
		baseQuery = " WHERE area_code = ?"
		args = append(args, areaCode)
	}

	database.DB.QueryRow("SELECT COUNT(*)"+baseQuery, args...).Scan(&total)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '待派修'", args...).Scan(&pending)
	database.DB.QueryRow("SELECT COUNT(*) "+baseQuery+" AND status = '已完成'", args...).Scan(&completed)

	var recoverySum float64
	var recoveryCount int
	rows, err := database.DB.Query("SELECT recovery_rate FROM close_conclusions WHERE order_id IN (SELECT id FROM repair_orders"+baseQuery+")", args...)
	if err == nil {
		for rows.Next() {
			var rate float64
			rows.Scan(&rate)
			recoverySum += rate
			recoveryCount++
		}
		rows.Close()
	}
	if recoveryCount > 0 {
		recoveryRate = recoverySum / float64(recoveryCount)
	}

	return total, pending, completed, recoveryRate, nil
}
