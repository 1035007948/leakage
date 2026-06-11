package schemas

import "time"

type MeterReadingCreateRequest struct {
	MeterCode string  `json:"meter_code"`
	MeterName string  `json:"meter_name"`
	AreaCode  string  `json:"area_code"`
	AreaName  string  `json:"area_name"`
	Reading   float64 `json:"reading"`
}

type MeterReadingUpdateRequest struct {
	Reading float64 `json:"reading"`
	Status  string  `json:"status,omitempty"`
}

type MeterReadingFilterRequest struct {
	AreaCode     string `json:"area_code"`
	Status       string `json:"status"`
	IsSuspicious bool   `json:"is_suspicious"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	Page         int    `json:"page"`
	PageSize     int    `json:"page_size"`
}

type MeterReadingResponse struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Data    []map[string]any `json:"data,omitempty"`
	Total   int64            `json:"total,omitempty"`
	Page    int              `json:"page,omitempty"`
	PageSize int             `json:"page_size,omitempty"`
}

type AreaPipelineCreateRequest struct {
	PipelineCode string  `json:"pipeline_code"`
	PipelineName string  `json:"pipeline_name"`
	AreaCode     string  `json:"area_code"`
	AreaName     string  `json:"area_name"`
	Length       float64 `json:"length"`
	Material     string  `json:"material"`
}

type AreaPipelineBatchImportRequest struct {
	Pipelines []AreaPipelineCreateRequest `json:"pipelines"`
}

type AreaPipelineReviewRequest struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Remark  string `json:"remark"`
}

type LeakageSuspectFilterRequest struct {
	AreaCode    string `json:"area_code"`
	Level       string `json:"level"`
	Status      string `json:"status"`
	Handler     string `json:"handler"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
}

type ReviewTaskCreateRequest struct {
	SuspectID   string `json:"suspect_id"`
	Handler     string `json:"handler"`
	WindowHours int    `json:"window_hours"`
	Priority    int    `json:"priority"`
	Remark      string `json:"remark"`
}

type ReviewTaskStatusUpdateRequest struct {
	Status      string `json:"status"`
	ReviewResult string `json:"review_result"`
	Remark      string `json:"remark"`
}

type ReviewTaskFilterRequest struct {
	AreaCode    string `json:"area_code"`
	Status      string `json:"status"`
	Handler     string `json:"handler"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
}

type ReviewTaskAggregateRequest struct {
	AreaCode  string `json:"area_code"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type RepairOrderCreateRequest struct {
	SuspectID    string `json:"suspect_id"`
	ReviewTaskID string `json:"review_task_id"`
	AreaCode     string `json:"area_code"`
	AreaName     string `json:"area_name"`
	Address      string `json:"address"`
	Handler      string `json:"handler"`
	HandlerPhone string `json:"handler_phone"`
	Priority     int    `json:"priority"`
	Remark       string `json:"remark"`
}

type RepairOrderStatusUpdateRequest struct {
	Status string `json:"status"`
	Remark string `json:"remark"`
}

type RepairOrderFilterRequest struct {
	AreaCode   string `json:"area_code"`
	Status     string `json:"status"`
	Handler    string `json:"handler"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

type WaterUsageCurveFilterRequest struct {
	AreaCode  string `json:"area_code"`
	RiskLevel string `json:"risk_level"`
	Page      int    `json:"page"`
	PageSize  int    `json:"page_size"`
}

type CloseConclusionCreateRequest struct {
	BatchCode    string  `json:"batch_code"`
	BatchName    string  `json:"batch_name"`
	SuspectID    string  `json:"suspect_id"`
	ReviewTaskID string  `json:"review_task_id"`
	OrderID      string  `json:"order_id"`
	AreaCode     string  `json:"area_code"`
	AreaName     string  `json:"area_name"`
	Conclusion   string  `json:"conclusion"`
	Reason       string  `json:"reason"`
	RecoveryRate float64 `json:"recovery_rate"`
}

type CloseConclusionProcessRequest struct {
	Status             string `json:"status"`
	ApprovedBy         string `json:"approved_by"`
	SecondReviewRemark string `json:"second_review_remark,omitempty"`
}

type RuleConfig struct {
	ID        string    `json:"id"`
	RuleCode  string    `json:"rule_code"`
	RuleName  string    `json:"rule_name"`
	Enabled   bool      `json:"enabled"`
	Params    string    `json:"params"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RuleConfigUpdateRequest struct {
	Enabled bool   `json:"enabled"`
	Params  string `json:"params"`
}

type CalculationRequest struct {
	Type     string `json:"type"`
	AreaCode  string `json:"area_code"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type CalculationResult struct {
	Type        string                 `json:"type"`
	Score       float64                `json:"score"`
	Rank        int                    `json:"rank"`
	Capacity    float64                `json:"capacity"`
	Warning     bool                   `json:"warning"`
	Reason      string                 `json:"reason"`
	Details     map[string]any         `json:"details,omitempty"`
}

type StatisticsRequest struct {
	AreaCode  string `json:"area_code"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type ExportRequest struct {
	Type     string `json:"type"`
	Format   string `json:"format"`
	AreaCode  string `json:"area_code"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type AuditLogFilterRequest struct {
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Action     string `json:"action"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

type APIResponse struct {
	Code     int         `json:"code"`
	Message  string      `json:"message"`
	Data     interface{} `json:"data,omitempty"`
	Total    int64       `json:"total,omitempty"`
	Page     int         `json:"page,omitempty"`
	PageSize int         `json:"page_size,omitempty"`
}
