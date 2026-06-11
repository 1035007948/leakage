package controllers

import (
	"leakage-api/src/models"
	"leakage-api/src/schemas"
	"leakage-api/src/services"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AreaPipelineController struct {
	service *services.AreaPipelineService
}

func NewAreaPipelineController() *AreaPipelineController {
	return &AreaPipelineController{
		service: services.NewAreaPipelineService(),
	}
}

func (c *AreaPipelineController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code": ctx.Query("area_code"),
		"status":    ctx.Query("status"),
		"page":      ctx.QueryInt("page", 1),
		"page_size": ctx.QueryInt("page_size", 20),
	}

	data, total, err := c.service.List(filter)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	result := make([]map[string]any, 0)
	for _, p := range data {
		result = append(result, map[string]any{
			"id":             p.ID,
			"pipeline_code": p.PipelineCode,
			"pipeline_name": p.PipelineName,
			"area_code":     p.AreaCode,
			"area_name":     p.AreaName,
			"status":        p.Status,
			"length":        p.Length,
			"material":      p.Material,
			"installed_date": p.InstalledDate,
			"updated_at":    p.UpdatedAt,
			"created_at":    p.CreatedAt,
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    result,
		Total:   total,
		Page:    filter["page"].(int),
		PageSize: filter["page_size"].(int),
	})
}

func (c *AreaPipelineController) BatchImport(ctx *fiber.Ctx) error {
	var req schemas.AreaPipelineBatchImportRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	pipelines := make([]*models.AreaPipeline, 0)
	for _, p := range req.Pipelines {
		pipelines = append(pipelines, &models.AreaPipeline{
			PipelineCode: p.PipelineCode,
			PipelineName: p.PipelineName,
			AreaCode:     p.AreaCode,
			AreaName:     p.AreaName,
			Length:       p.Length,
			Material:     p.Material,
		})
	}

	if err := c.service.CreateBatch(pipelines); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.Status(201).JSON(schemas.APIResponse{
		Code:    201,
		Message: "批量导入成功",
		Data:    len(pipelines),
	})
}

func (c *AreaPipelineController) Review(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req schemas.AreaPipelineReviewRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	if err := c.service.Review(id, req.Remark); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "复核成功",
	})
}

func (c *AreaPipelineController) UpdateStatus(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	status := ctx.Query("status", "正常")

	var pipelineStatus models.PipelineStatus
	switch status {
	case "正常":
		pipelineStatus = models.PipelineStatusNormal
	case "漏水中":
		pipelineStatus = models.PipelineStatusLeaking
	case "维修中":
		pipelineStatus = models.PipelineStatusRepairing
	case "阻塞":
		pipelineStatus = models.PipelineStatusBlocked
	default:
		pipelineStatus = models.PipelineStatusNormal
	}

	if err := c.service.UpdateStatus(id, pipelineStatus); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "状态更新成功",
	})
}

type ReviewTaskController struct {
	service         *services.ReviewTaskService
	auditService    *services.AuditLogService
}

func NewReviewTaskController() *ReviewTaskController {
	return &ReviewTaskController{
		service:      services.NewReviewTaskService(),
		auditService: services.NewAuditLogService(),
	}
}

func (c *ReviewTaskController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code":  ctx.Query("area_code"),
		"status":     ctx.Query("status"),
		"handler":    ctx.Query("handler"),
		"start_date": ctx.Query("start_date"),
		"end_date":   ctx.Query("end_date"),
		"page":       ctx.QueryInt("page", 1),
		"page_size":  ctx.QueryInt("page_size", 20),
	}

	data, total, err := c.service.List(filter)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	result := make([]map[string]any, 0)
	for _, t := range data {
		result = append(result, map[string]any{
			"id":            t.ID,
			"task_code":    t.TaskCode,
			"task_name":    t.TaskName,
			"suspect_id":   t.SuspectID,
			"suspect_code": t.SuspectCode,
			"area_code":    t.AreaCode,
			"area_name":    t.AreaName,
			"handler":      t.Handler,
			"window_start": t.WindowStart,
			"window_end":   t.WindowEnd,
			"status":       t.Status,
			"priority":     t.Priority,
			"overdue_level": t.OverdueLevel,
			"remark":       t.Remark,
			"review_result": t.ReviewResult,
			"completed_at": t.CompletedAt,
			"created_at":   t.CreatedAt,
			"updated_at":   t.UpdatedAt,
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    result,
		Total:   total,
		Page:    filter["page"].(int),
		PageSize: filter["page_size"].(int),
	})
}

func (c *ReviewTaskController) Create(ctx *fiber.Ctx) error {
	var req schemas.ReviewTaskCreateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	if req.WindowHours == 0 {
		req.WindowHours = 24
	}

	data, err := c.service.Create(&struct {
		SuspectID   string
		Handler     string
		WindowHours int
		Priority    int
		Remark      string
	}{
		SuspectID:   req.SuspectID,
		Handler:     req.Handler,
		WindowHours: req.WindowHours,
		Priority:    req.Priority,
		Remark:      req.Remark,
	})

	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	c.auditService.Log("review_task", data.ID, "create", "system", "", "")

	return ctx.Status(201).JSON(schemas.APIResponse{
		Code:    201,
		Message: "复核任务创建成功",
		Data:    data,
	})
}

func (c *ReviewTaskController) UpdateStatus(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req schemas.ReviewTaskStatusUpdateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	var status models.ReviewTaskStatus
	switch req.Status {
	case "待复核":
		status = models.ReviewTaskStatusPending
	case "已指派":
		status = models.ReviewTaskStatusAssigned
	case "复核中":
		status = models.ReviewTaskStatusOngoing
	case "已超时":
		status = models.ReviewTaskStatusOverdue
	case "已完成":
		status = models.ReviewTaskStatusCompleted
	default:
		status = models.ReviewTaskStatusPending
	}

	if err := c.service.UpdateStatus(id, status, req.ReviewResult, req.Remark); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	c.auditService.Log("review_task", id, "status_update", "system", req.Status, req.Remark)

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "状态更新成功",
	})
}

func (c *ReviewTaskController) Aggregate(ctx *fiber.Ctx) error {
	areaCode := ctx.Query("area_code")
	startDate := ctx.Query("start_date")
	endDate := ctx.Query("end_date")

	if startDate == "" {
		startDate = time.Now().AddDate(0, -1, 0).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	result, err := c.service.AggregateByArea(areaCode, startDate, endDate)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    result,
	})
}

func (c *ReviewTaskController) CheckOverdue(ctx *fiber.Ctx) error {
	overdueTasks, err := c.service.CheckOverdueTasks()
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	for _, task := range overdueTasks {
		c.auditService.Log("review_task", task.ID, "overdue_alert", "system",
			"overdue_level_increased", "")
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "超时检查完成",
		Data:    len(overdueTasks),
	})
}

type RepairOrderController struct {
	service      *services.RepairOrderService
	auditService *services.AuditLogService
}

func NewRepairOrderController() *RepairOrderController {
	return &RepairOrderController{
		service:      services.NewRepairOrderService(),
		auditService: services.NewAuditLogService(),
	}
}

func (c *RepairOrderController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code":  ctx.Query("area_code"),
		"status":     ctx.Query("status"),
		"handler":    ctx.Query("handler"),
		"start_date": ctx.Query("start_date"),
		"end_date":   ctx.Query("end_date"),
		"page":       ctx.QueryInt("page", 1),
		"page_size":  ctx.QueryInt("page_size", 20),
	}

	data, total, err := c.service.List(filter)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	result := make([]map[string]any, 0)
	for _, o := range data {
		result = append(result, map[string]any{
			"id":            o.ID,
			"order_code":   o.OrderCode,
			"order_name":   o.OrderName,
			"suspect_id":   o.SuspectID,
			"suspect_code": o.SuspectCode,
			"review_task_id": o.ReviewTaskID,
			"area_code":    o.AreaCode,
			"area_name":    o.AreaName,
			"address":      o.Address,
			"status":       o.Status,
			"handler":      o.Handler,
			"handler_phone": o.HandlerPhone,
			"priority":     o.Priority,
			"remark":       o.Remark,
			"assigned_time": o.AssignedTime,
			"completed_at": o.CompletedAt,
			"closed_at":    o.ClosedAt,
			"created_at":   o.CreatedAt,
			"updated_at":   o.UpdatedAt,
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    result,
		Total:   total,
		Page:    filter["page"].(int),
		PageSize: filter["page_size"].(int),
	})
}

func (c *RepairOrderController) Create(ctx *fiber.Ctx) error {
	var req schemas.RepairOrderCreateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	data, err := c.service.Create(&struct {
		SuspectID    string
		ReviewTaskID string
		AreaCode     string
		AreaName     string
		Address      string
		Handler      string
		HandlerPhone string
		Priority     int
		Remark       string
	}{
		SuspectID:    req.SuspectID,
		ReviewTaskID: req.ReviewTaskID,
		AreaCode:     req.AreaCode,
		AreaName:     req.AreaName,
		Address:      req.Address,
		Handler:      req.Handler,
		HandlerPhone: req.HandlerPhone,
		Priority:     req.Priority,
		Remark:       req.Remark,
	})

	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	c.auditService.Log("repair_order", data.ID, "create", "system", "", "")

	return ctx.Status(201).JSON(schemas.APIResponse{
		Code:    201,
		Message: "派修单创建成功",
		Data:    data,
	})
}

func (c *RepairOrderController) UpdateStatus(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req schemas.RepairOrderStatusUpdateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	var status models.RepairOrderStatus
	switch req.Status {
	case "待派修":
		status = models.RepairOrderStatusPending
	case "已指派":
		status = models.RepairOrderStatusAssigned
	case "已接单":
		status = models.RepairOrderStatusAccepted
	case "已完成":
		status = models.RepairOrderStatusCompleted
	case "已关闭":
		status = models.RepairOrderStatusClosed
	default:
		status = models.RepairOrderStatusPending
	}

	if err := c.service.UpdateStatus(id, status, req.Remark); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	c.auditService.Log("repair_order", id, "status_update", "system", req.Status, req.Remark)

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "状态更新成功",
	})
}

func (c *RepairOrderController) GetHistory(ctx *fiber.Ctx) error {
	suspectID := ctx.Query("suspect_id")
	if suspectID == "" {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "漏损疑点ID不能为空",
		})
	}

	data, err := c.service.GetHistory(suspectID)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

type WaterUsageCurveController struct {
	service      *services.WaterUsageCurveService
	conclusionService *services.CloseConclusionService
}

func NewWaterUsageCurveController() *WaterUsageCurveController {
	return &WaterUsageCurveController{
		service:      services.NewWaterUsageCurveService(),
		conclusionService: services.NewCloseConclusionService(),
	}
}

func (c *WaterUsageCurveController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code":  ctx.Query("area_code"),
		"risk_level": ctx.Query("risk_level"),
		"page":       ctx.QueryInt("page", 1),
		"page_size":  ctx.QueryInt("page_size", 20),
	}

	data, total, err := c.service.List(filter)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	result := make([]map[string]any, 0)
	for _, curve := range data {
		result = append(result, map[string]any{
			"id":               curve.ID,
			"curve_code":      curve.CurveCode,
			"curve_name":      curve.CurveName,
			"meter_code":      curve.MeterCode,
			"meter_name":      curve.MeterName,
			"area_code":       curve.AreaCode,
			"area_name":       curve.AreaName,
			"risk_level":      curve.RiskLevel,
			"avg_consumption": curve.AvgConsumption,
			"max_consumption": curve.MaxConsumption,
			"min_consumption": curve.MinConsumption,
			"peak_hour":       curve.PeakHour,
			"data_points":     curve.DataPoints,
			"curve_type":      curve.CurveType,
			"conclusion":      curve.Conclusion,
			"conclusion_time": curve.ConclusionTime,
			"updated_at":      curve.UpdatedAt,
			"created_at":      curve.CreatedAt,
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    result,
		Total:   total,
		Page:    filter["page"].(int),
		PageSize: filter["page_size"].(int),
	})
}

func (c *WaterUsageCurveController) ProcessConclusion(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req struct {
		Conclusion string `json:"conclusion"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	if err := c.service.ProcessConclusion(id, req.Conclusion); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	curve, _ := c.service.GetByID(id)
	if curve != nil && req.Conclusion == "已回落" {
		conclusion := &models.CloseConclusion{
			BatchCode:    "CL-" + uuid.New().String()[:8],
			BatchName:    "用水曲线回落结论",
			SuspectID:    curve.MeterCode,
			SuspectCode:  curve.CurveCode,
			AreaCode:     curve.AreaCode,
			AreaName:     curve.AreaName,
			Status:       "待处理",
			Conclusion:   "用水曲线恢复正常",
			RecoveryRate: 100,
			IsSecondReview: false,
		}
		c.conclusionService.Create(conclusion)
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "结论处理成功",
	})
}

func (c *WaterUsageCurveController) GetHighRisk(ctx *fiber.Ctx) error {
	data, err := c.service.GetHighRisk()
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}
