package routes

import (
	"leakage-api/src/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"service": "leakage-api",
		})
	})

	api := app.Group("/api/v1")

	meterReadingCtrl := controllers.NewMeterReadingController()
	meterRoutes := api.Group("/meter-readings")
	meterRoutes.Get("/", meterReadingCtrl.List)
	meterRoutes.Post("/", meterReadingCtrl.Create)
	meterRoutes.Get("/:id", meterReadingCtrl.GetByID)
	meterRoutes.Put("/:id", meterReadingCtrl.Update)
	meterRoutes.Put("/:id/status", meterReadingCtrl.UpdateStatus)

	suspectCtrl := controllers.NewLeakageSuspectController()
	suspectRoutes := api.Group("/leakage-suspects")
	suspectRoutes.Get("/", suspectCtrl.List)
	suspectRoutes.Get("/:id", suspectCtrl.GetByID)
	suspectRoutes.Put("/:id/status", suspectCtrl.UpdateStatus)
	suspectRoutes.Post("/create-from-meter", suspectCtrl.CreateFromMeter)

	pipelineCtrl := controllers.NewAreaPipelineController()
	pipelineRoutes := api.Group("/area-pipelines")
	pipelineRoutes.Get("/", pipelineCtrl.List)
	pipelineRoutes.Post("/batch-import", pipelineCtrl.BatchImport)
	pipelineRoutes.Put("/:id/review", pipelineCtrl.Review)
	pipelineRoutes.Put("/:id/status", pipelineCtrl.UpdateStatus)

	reviewTaskCtrl := controllers.NewReviewTaskController()
	reviewTaskRoutes := api.Group("/review-tasks")
	reviewTaskRoutes.Get("/", reviewTaskCtrl.List)
	reviewTaskRoutes.Post("/", reviewTaskCtrl.Create)
	reviewTaskRoutes.Put("/:id/status", reviewTaskCtrl.UpdateStatus)
	reviewTaskRoutes.Get("/aggregate", reviewTaskCtrl.Aggregate)
	reviewTaskRoutes.Post("/check-overdue", reviewTaskCtrl.CheckOverdue)

	repairOrderCtrl := controllers.NewRepairOrderController()
	repairOrderRoutes := api.Group("/repair-orders")
	repairOrderRoutes.Get("/", repairOrderCtrl.List)
	repairOrderRoutes.Post("/", repairOrderCtrl.Create)
	repairOrderRoutes.Put("/:id/status", repairOrderCtrl.UpdateStatus)
	repairOrderRoutes.Get("/history", repairOrderCtrl.GetHistory)

	curveCtrl := controllers.NewWaterUsageCurveController()
	curveRoutes := api.Group("/water-curves")
	curveRoutes.Get("/", curveCtrl.List)
	curveRoutes.Put("/:id/conclusion", curveCtrl.ProcessConclusion)
	curveRoutes.Get("/high-risk", curveCtrl.GetHighRisk)

	conclusionCtrl := controllers.NewCloseConclusionController()
	conclusionRoutes := api.Group("/close-conclusions")
	conclusionRoutes.Get("/", conclusionCtrl.List)
	conclusionRoutes.Post("/", conclusionCtrl.Create)
	conclusionRoutes.Put("/:id/process", conclusionCtrl.Process)
	conclusionRoutes.Get("/by-suspect", conclusionCtrl.GetBySuspectID)

	calcCtrl := controllers.NewCalculationController()
	calcRoutes := api.Group("/calculate")
	calcRoutes.Post("/", calcCtrl.Calculate)
	calcRoutes.Get("/area-priority", calcCtrl.GetAreaPriority)
	calcRoutes.Get("/conflicts", calcCtrl.CheckConflicts)
	calcRoutes.Get("/warnings", calcCtrl.GetWarnings)

	ruleCtrl := controllers.NewRuleConfigController()
	ruleRoutes := api.Group("/rules")
	ruleRoutes.Get("/", ruleCtrl.List)
	ruleRoutes.Put("/:id/enabled", ruleCtrl.UpdateEnabled)
	ruleRoutes.Put("/:id/params", ruleCtrl.UpdateParams)

	statsCtrl := controllers.NewStatisticsController()
	statsRoutes := api.Group("/statistics")
	statsRoutes.Get("/overall", statsCtrl.GetOverall)

	exportCtrl := controllers.NewExportController()
	exportRoutes := api.Group("/export")
	exportRoutes.Get("/", exportCtrl.Export)

	auditCtrl := controllers.NewAuditLogController()
	auditRoutes := api.Group("/audit")
	auditRoutes.Get("/", auditCtrl.List)
	auditRoutes.Get("/entity", auditCtrl.GetByEntity)

	seedCtrl := controllers.NewSeedController()
	api.Post("/seed/reset", seedCtrl.Reset)
}
