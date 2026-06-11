package controllers

import (
	"leakage-api/src/models"
	"leakage-api/src/schemas"
	"leakage-api/src/services"

	"github.com/gofiber/fiber/v2"
)

type MeterReadingController struct {
	service *services.MeterReadingService
}

func NewMeterReadingController() *MeterReadingController {
	return &MeterReadingController{
		service: services.NewMeterReadingService(),
	}
}

func (c *MeterReadingController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code":  ctx.Query("area_code"),
		"status":     ctx.Query("status"),
		"start_date": ctx.Query("start_date"),
		"end_date":   ctx.Query("end_date"),
		"page":       ctx.QueryInt("page", 1),
		"page_size":  ctx.QueryInt("page_size", 20),
	}

	if ctx.Query("is_suspicious") == "true" {
		filter["is_suspicious"] = true
	}

	data, total, err := c.service.List(filter)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	result := make([]map[string]any, 0)
	for _, m := range data {
		result = append(result, map[string]any{
			"id":                 m.ID,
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
			"reading_time":      m.ReadingTime,
			"updated_at":        m.UpdatedAt,
			"created_at":        m.CreatedAt,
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

func (c *MeterReadingController) Create(ctx *fiber.Ctx) error {
	var req schemas.MeterReadingCreateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	data, err := c.service.Create(&struct {
		MeterCode string
		MeterName string
		AreaCode  string
		AreaName  string
		Reading   float64
	}{
		MeterCode: req.MeterCode,
		MeterName: req.MeterName,
		AreaCode:  req.AreaCode,
		AreaName:  req.AreaName,
		Reading:   req.Reading,
	})

	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.Status(201).JSON(schemas.APIResponse{
		Code:    201,
		Message: "水表读数创建成功",
		Data:    data,
	})
}

func (c *MeterReadingController) Update(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var req schemas.MeterReadingUpdateRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "无效的请求数据",
		})
	}

	data, err := c.service.Update(id, req.Reading)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "水表读数更新成功",
		Data:    data,
	})
}

func (c *MeterReadingController) GetByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	data, err := c.service.GetByID(id)
	if err != nil {
		return ctx.Status(404).JSON(schemas.APIResponse{
			Code:    404,
			Message: "水表读数不存在",
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

func (c *MeterReadingController) UpdateStatus(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	status := ctx.Query("status", "正常")

	var meterStatus models.MeterStatus
	switch status {
	case "正常":
		meterStatus = models.MeterStatusNormal
	case "异常":
		meterStatus = models.MeterStatusAbnormal
	case "预警":
		meterStatus = models.MeterStatusWarning
	case "离线":
		meterStatus = models.MeterStatusOffline
	default:
		meterStatus = models.MeterStatusNormal
	}

	if err := c.service.UpdateStatus(id, meterStatus); err != nil {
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

type LeakageSuspectController struct {
	service *services.LeakageSuspectService
}

func NewLeakageSuspectController() *LeakageSuspectController {
	return &LeakageSuspectController{
		service: services.NewLeakageSuspectService(),
	}
}

func (c *LeakageSuspectController) List(ctx *fiber.Ctx) error {
	filter := map[string]any{
		"area_code":  ctx.Query("area_code"),
		"level":      ctx.Query("level"),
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
	for _, s := range data {
		result = append(result, map[string]any{
			"id":                s.ID,
			"suspect_code":      s.SuspectCode,
			"suspect_name":      s.SuspectName,
			"meter_code":        s.MeterCode,
			"meter_name":        s.MeterName,
			"area_code":         s.AreaCode,
			"area_name":         s.AreaName,
			"level":             s.Level,
			"status":            s.Status,
			"handler":           s.Handler,
			"handler_phone":     s.HandlerPhone,
			"increase_rate":     s.IncreaseRate,
			"night_min_flow":    s.NightMinFlow,
			"adjacent_diff":     s.AdjacentDiff,
			"suspicious_score": s.SuspiciousScore,
			"assigned_time":     s.AssignedTime,
			"completed_time":   s.CompletedTime,
			"created_at":       s.CreatedAt,
			"updated_at":       s.UpdatedAt,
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

func (c *LeakageSuspectController) GetByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	data, err := c.service.GetByID(id)
	if err != nil {
		return ctx.Status(404).JSON(schemas.APIResponse{
			Code:    404,
			Message: "漏损疑点不存在",
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

func (c *LeakageSuspectController) UpdateStatus(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	status := ctx.Query("status", "待复核")

	if err := c.service.UpdateStatus(id, status); err != nil {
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

func (c *LeakageSuspectController) CreateFromMeter(ctx *fiber.Ctx) error {
	meterCode := ctx.Query("meter_code")
	if meterCode == "" {
		return ctx.Status(400).JSON(schemas.APIResponse{
			Code:    400,
			Message: "水表编号不能为空",
		})
	}

	data, err := c.service.CreateFromMeter(meterCode)
	if err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
	}

	return ctx.Status(201).JSON(schemas.APIResponse{
		Code:    201,
		Message: "漏损疑点创建成功",
		Data:    data,
	})
}
