package models

import (
	"time"
)

type MeterStatus string

const (
	MeterStatusNormal    MeterStatus = "正常"
	MeterStatusAbnormal MeterStatus = "异常"
	MeterStatusWarning  MeterStatus = "预警"
	MeterStatusOffline  MeterStatus = "离线"
)

type MeterReading struct {
	ID          string      `json:"id"`
	MeterCode   string      `json:"meter_code"`
	MeterName   string      `json:"meter_name"`
	AreaCode    string      `json:"area_code"`
	AreaName    string      `json:"area_name"`
	Reading     float64     `json:"reading"`
	PrevReading float64     `json:"prev_reading"`
	Consumption float64     `json:"consumption"`
	Status      MeterStatus `json:"status"`
	IsSuspicious bool       `json:"is_suspicious"`
	SuspiciousReason string `json:"suspicious_reason,omitempty"`
	ReadingTime time.Time   `json:"reading_time"`
	UpdatedAt   time.Time   `json:"updated_at"`
	CreatedAt   time.Time   `json:"created_at"`
}

type PipelineStatus string

const (
	PipelineStatusNormal    PipelineStatus = "正常"
	PipelineStatusLeaking   PipelineStatus = "漏水中"
	PipelineStatusRepairing PipelineStatus = "维修中"
	PipelineStatusBlocked   PipelineStatus = "阻塞"
)

type AreaPipeline struct {
	ID           string         `json:"id"`
	PipelineCode string         `json:"pipeline_code"`
	PipelineName string         `json:"pipeline_name"`
	AreaCode     string         `json:"area_code"`
	AreaName     string         `json:"area_name"`
	Status       PipelineStatus `json:"status"`
	Length       float64        `json:"length"`
	Material     string         `json:"material"`
	InstalledDate time.Time     `json:"installed_date"`
	UpdatedAt    time.Time      `json:"updated_at"`
	CreatedAt    time.Time      `json:"created_at"`
}

type SuspectLevel string

const (
	SuspectLevelLow    SuspectLevel = "低"
	SuspectLevelMedium SuspectLevel = "中"
	SuspectLevelHigh   SuspectLevel = "高"
	SuspectLevelCritical SuspectLevel = "严重"
)

type LeakageSuspect struct {
	ID               string        `json:"id"`
	SuspectCode      string        `json:"suspect_code"`
	SuspectName      string        `json:"suspect_name"`
	MeterCode        string        `json:"meter_code"`
	MeterName        string        `json:"meter_name"`
	AreaCode         string        `json:"area_code"`
	AreaName         string        `json:"area_name"`
	Level            SuspectLevel  `json:"level"`
	Status           string        `json:"status"`
	Handler          string        `json:"handler"`
	HandlerPhone     string        `json:"handler_phone"`
	IncreaseRate     float64       `json:"increase_rate"`
	NightMinFlow     float64       `json:"night_min_flow"`
	AdjacentDiff     float64       `json:"adjacent_diff"`
	SuspiciousScore  float64       `json:"suspicious_score"`
	AssignedTime     *time.Time    `json:"assigned_time,omitempty"`
	CompletedTime    *time.Time    `json:"completed_time,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

type ReviewTaskStatus string

const (
	ReviewTaskStatusPending   ReviewTaskStatus = "待复核"
	ReviewTaskStatusAssigned ReviewTaskStatus = "已指派"
	ReviewTaskStatusOngoing  ReviewTaskStatus = "复核中"
	ReviewTaskStatusOverdue  ReviewTaskStatus = "已超时"
	ReviewTaskStatusCompleted ReviewTaskStatus = "已完成"
)

type ReviewTask struct {
	ID             string           `json:"id"`
	TaskCode       string           `json:"task_code"`
	TaskName       string           `json:"task_name"`
	SuspectID      string           `json:"suspect_id"`
	SuspectCode    string           `json:"suspect_code"`
	AreaCode       string           `json:"area_code"`
	AreaName       string           `json:"area_name"`
	Handler        string           `json:"handler"`
	WindowStart    time.Time        `json:"window_start"`
	WindowEnd      time.Time        `json:"window_end"`
	Status         ReviewTaskStatus `json:"status"`
	Priority       int              `json:"priority"`
	OverdueLevel   int              `json:"overdue_level"`
	Remark         string           `json:"remark"`
	ReviewResult    string           `json:"review_result,omitempty"`
	CompletedAt    *time.Time       `json:"completed_at,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

type RepairOrderStatus string

const (
	RepairOrderStatusPending   RepairOrderStatus = "待派修"
	RepairOrderStatusAssigned  RepairOrderStatus = "已指派"
	RepairOrderStatusAccepted  RepairOrderStatus = "已接单"
	RepairOrderStatusCompleted RepairOrderStatus = "已完成"
	RepairOrderStatusClosed    RepairOrderStatus = "已关闭"
)

type RepairOrder struct {
	ID             string            `json:"id"`
	OrderCode      string            `json:"order_code"`
	OrderName      string            `json:"order_name"`
	SuspectID      string            `json:"suspect_id"`
	SuspectCode    string            `json:"suspect_code"`
	ReviewTaskID   string            `json:"review_task_id"`
	AreaCode       string            `json:"area_code"`
	AreaName       string            `json:"area_name"`
	Address        string            `json:"address"`
	Status         RepairOrderStatus `json:"status"`
	Handler        string            `json:"handler"`
	HandlerPhone   string            `json:"handler_phone"`
	Priority       int               `json:"priority"`
	Remark         string            `json:"remark"`
	AssignedTime   *time.Time        `json:"assigned_time,omitempty"`
	CompletedAt    *time.Time        `json:"completed_at,omitempty"`
	ClosedAt       *time.Time        `json:"closed_at,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type RiskLevel string

const (
	RiskLevelLow      RiskLevel = "低"
	RiskLevelMedium   RiskLevel = "中"
	RiskLevelHigh     RiskLevel = "高"
	RiskLevelCritical RiskLevel = "严重"
)

type WaterUsageCurve struct {
	ID           string     `json:"id"`
	CurveCode    string     `json:"curve_code"`
	CurveName    string     `json:"curve_name"`
	MeterCode    string     `json:"meter_code"`
	MeterName    string     `json:"meter_name"`
	AreaCode     string     `json:"area_code"`
	AreaName     string     `json:"area_name"`
	RiskLevel    RiskLevel  `json:"risk_level"`
	AvgConsumption float64  `json:"avg_consumption"`
	MaxConsumption float64  `json:"max_consumption"`
	MinConsumption float64  `json:"min_consumption"`
	PeakHour     int        `json:"peak_hour"`
	DataPoints   int        `json:"data_points"`
	CurveType    string     `json:"curve_type"`
	Conclusion   string     `json:"conclusion,omitempty"`
	ConclusionTime *time.Time `json:"conclusion_time,omitempty"`
	UpdatedAt    time.Time  `json:"updated_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

type CloseConclusionStatus string

const (
	CloseConclusionStatusPending  CloseConclusionStatus = "待处理"
	CloseConclusionStatusApproved CloseConclusionStatus = "已确认"
	CloseConclusionStatusRejected CloseConclusionStatus = "已驳回"
	CloseConclusionStatusClosed   CloseConclusionStatus = "已关闭"
)

type CloseConclusion struct {
	ID           string                `json:"id"`
	BatchCode    string                `json:"batch_code"`
	BatchName    string                `json:"batch_name"`
	SuspectID    string                `json:"suspect_id"`
	SuspectCode  string                `json:"suspect_code"`
	ReviewTaskID string                `json:"review_task_id"`
	OrderID      string                `json:"order_id"`
	AreaCode     string                `json:"area_code"`
	AreaName     string                `json:"area_name"`
	Status       CloseConclusionStatus `json:"status"`
	Conclusion   string                `json:"conclusion"`
	Reason       string                `json:"reason"`
	RecoveryRate float64               `json:"recovery_rate"`
	IsSecondReview bool                `json:"is_second_review"`
	SecondReviewRemark string          `json:"second_review_remark,omitempty"`
	ApprovedBy   string                `json:"approved_by"`
	ApprovedAt   *time.Time            `json:"approved_at,omitempty"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

type AuditLog struct {
	ID         string    `json:"id"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	Action     string    `json:"action"`
	Operator   string    `json:"operator"`
	Changes    string    `json:"changes"`
	Remark     string    `json:"remark,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type RuleConfig struct {
	ID        string    `json:"id"`
	RuleCode  string    `json:"rule_code"`
	RuleName  string    `json:"rule_name"`
	Enabled   bool      `json:"enabled"`
	Params    string    `json:"params"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Statistics struct {
	TotalMeters            int     `json:"total_meters"`
	NormalMeters           int     `json:"normal_meters"`
	SuspiciousMeters       int     `json:"suspicious_meters"`
	TotalSuspects          int     `json:"total_suspects"`
	PendingSuspects        int     `json:"pending_suspects"`
	HighLevelSuspects      int     `json:"high_level_suspects"`
	TotalReviewTasks       int     `json:"total_review_tasks"`
	OverdueTasks           int     `json:"overdue_tasks"`
	CompletionRate         float64 `json:"completion_rate"`
	TotalRepairOrders      int     `json:"total_repair_orders"`
	PendingOrders          int     `json:"pending_orders"`
	CompletedOrders        int     `json:"completed_orders"`
	RecoveryRate           float64 `json:"recovery_rate"`
	DetectionRate          float64 `json:"detection_rate"`
	AreaPipelineCount      int     `json:"area_pipeline_count"`
	ActivePipelines        int     `json:"active_pipelines"`
}
