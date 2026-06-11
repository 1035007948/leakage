package controllers

import (
	"leakage-api/src/models"
	"leakage-api/src/schemas"
	"leakage-api/src/services"

	"github.com/gofiber/fiber/v2"
)

type CloseConclusionController struct {
	service *services.CloseConclusionService
}

func NewCloseConclusionController() *CloseConclusionController {
	return &CloseConclusionController{
		service: services.NewCloseConclusionService(),
	}
}

func (c *CloseConclusionController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code":  ctx.Query("area_code"),
		"status":     ctx.Query("status"),
		"batch_code": ctx.Query("batch_code"),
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
	for _, cc := range data {
		result = append(result, map[string]any{
			"id":                  cc.ID,
			"batch_code":         cc.BatchCode,
			"batch_name":         cc.BatchName,
			"suspect_id":         cc.SuspectID,
			"suspect_code":       cc.SuspectCode,
			"review_task_id":     cc.ReviewTaskID,
			"order_id":           cc.OrderID,
			"area_code":          cc.AreaCode,
			"area_name":          cc.AreaName,
			"status":             cc.Status,
			"conclusion":         cc.Conclusion,
			"reason":             cc.Reason,
			"recovery_rate":      cc.RecoveryRate,
			"is_second_review":   cc.IsSecondReview,
			"second_review_remark": cc.SecondReviewRemark,
			"approved_by":        cc.ApprovedBy,
			"approved_at":        cc.ApprovedAt,
			"created_at":         cc.CreatedAt,
			"updated_at":         cc.UpdatedAt,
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

func (c *CloseConclusionController) Create(ctx *fiber.Ctx) error {
	var req schemas.CloseConclusionCreateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	conclusion := &models.CloseConclusion{
		BatchCode:    req.BatchCode,
		BatchName:    req.BatchName,
		SuspectID:    req.SuspectID,
		ReviewTaskID: req.ReviewTaskID,
		OrderID:      req.OrderID,
		AreaCode:     req.AreaCode,
		AreaName:     req.AreaName,
		Conclusion:   req.Conclusion,
		Reason:       req.Reason,
		RecoveryRate: req.RecoveryRate,
	}

	if err := c.service.Create(conclusion); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.Status(201).JSON(schemas.APIResponse{
		Code:    201,
		Message: "关闭结论创建成功",
		Data:    conclusion,
	})
}

func (c *CloseConclusionController) Process(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req schemas.CloseConclusionProcessRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	var status models.CloseConclusionStatus
	switch req.Status {
	case "待处理":
		status = models.CloseConclusionStatusPending
	case "已确认":
		status = models.CloseConclusionStatusApproved
	case "已驳回":
		status = models.CloseConclusionStatusRejected
	case "已关闭":
		status = models.CloseConclusionStatusClosed
	default:
		status = models.CloseConclusionStatusPending
	}

	if err := c.service.Process(id, status, req.ApprovedBy); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	if req.SecondReviewRemark != "" {
		c.service.CreateSecondReview(id, req.SecondReviewRemark)
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "处理成功",
	})
}

func (c *CloseConclusionController) GetBySuspectID(ctx *fiber.Ctx) error {
	suspectID := ctx.Query("suspect_id")
	if suspectID == "" {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "漏损疑点ID不能为空",
		})
	}

	data, err := c.service.GetBySuspectID(suspectID)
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

type CalculationController struct {
	service *services.CalculationService
}

func NewCalculationController() *CalculationController {
	return &CalculationController{
		service: services.NewCalculationService(),
	}
}

func (c *CalculationController) Calculate(ctx *fiber.Ctx) error {
	var req schemas.CalculationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	if req.Type == "" {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "计算类型不能为空",
		})
	}

	result, err := c.service.CalculateByType(&req)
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

func (c *CalculationController) GetAreaPriority(ctx *fiber.Ctx) error {
	priorities, err := c.service.CalculateAreaLeakagePriority()
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    priorities,
	})
}

func (c *CalculationController) CheckConflicts(ctx *fiber.Ctx) error {
	conflicts, err := c.service.CheckSchedulingConflicts()
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    conflicts,
	})
}

func (c *CalculationController) GetWarnings(ctx *fiber.Ctx) error {
	warnings, err := c.service.GenerateWarnings()
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    warnings,
	})
}

type StatisticsController struct {
	service *services.StatisticsService
}

func NewStatisticsController() *StatisticsController {
	return &StatisticsController{
		service: services.NewStatisticsService(),
	}
}

func (c *StatisticsController) GetOverall(ctx *fiber.Ctx) error {
	areaCode := ctx.Query("area_code")

	stats, err := c.service.GetOverall(areaCode)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    stats,
	})
}

type ExportController struct {
	service *services.ExportService
}

func NewExportController() *ExportController {
	return &ExportController{
		service: services.NewExportService(),
	}
}

func (c *ExportController) Export(ctx *fiber.Ctx) error {
	exportType := ctx.Query("type", "meter_readings")
	format := ctx.Query("format", "json")
	areaCode := ctx.Query("area_code")
	startDate := ctx.Query("start_date")
	endDate := ctx.Query("end_date")

	data, filename, err := c.service.Export(exportType, format, areaCode, startDate, endDate)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	ctx.Set("Content-Type", "application/json")
	ctx.Set("Content-Disposition", "attachment; filename="+filename)

	return ctx.Send(data)
}

type AuditLogController struct {
	service *services.AuditLogService
}

func NewAuditLogController() *AuditLogController {
	return &AuditLogController{
		service: services.NewAuditLogService(),
	}
}

func (c *AuditLogController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"entity_type": ctx.Query("entity_type"),
		"entity_id":   ctx.Query("entity_id"),
		"action":     ctx.Query("action"),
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
	for _, log := range data {
		result = append(result, map[string]any{
			"id":          log.ID,
			"entity_type": log.EntityType,
			"entity_id":   log.EntityID,
			"action":     log.Action,
			"operator":   log.Operator,
			"changes":    log.Changes,
			"remark":     log.Remark,
			"created_at": log.CreatedAt,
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

func (c *AuditLogController) GetByEntity(ctx *fiber.Ctx) error {
	entityType := ctx.Query("entity_type")
	entityID := ctx.Query("entity_id")

	if entityType == "" || entityID == "" {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "实体类型和ID不能为空",
		})
	}

	data, err := c.service.GetByEntity(entityType, entityID)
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

type RuleConfigController struct {
	service *services.RuleConfigService
}

func NewRuleConfigController() *RuleConfigController {
	return &RuleConfigController{
		service: services.NewRuleConfigService(),
	}
}

func (c *RuleConfigController) List(ctx *fiber.Ctx) error {
	data, err := c.service.GetAll()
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

func (c *RuleConfigController) UpdateEnabled(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	if err := c.service.UpdateEnabled(id, req.Enabled); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "启用状态更新成功",
	})
}

func (c *RuleConfigController) UpdateParams(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req struct {
		Params string `json:"params"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	if err := c.service.UpdateParams(id, req.Params); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "规则参数更新成功",
	})
}
