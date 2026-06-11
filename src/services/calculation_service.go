package services

import (
	"encoding/json"
	"fmt"
	"leakage-api/src/models"
	"leakage-api/src/repositories"
	"leakage-api/src/schemas"
	"sort"
)

type CalculationService struct {
	meterRepo     *repositories.MeterReadingRepository
	suspectRepo   *repositories.LeakageSuspectRepository
	reviewRepo    *repositories.ReviewTaskRepository
	repairRepo    *repositories.RepairOrderRepository
	curveRepo     *repositories.WaterUsageCurveRepository
	pipelineRepo  *repositories.AreaPipelineRepository
	conclusionRepo *repositories.CloseConclusionRepository
	ruleConfigRepo *repositories.RuleConfigRepository
}

func NewCalculationService() *CalculationService {
	return &CalculationService{
		meterRepo:      repositories.NewMeterReadingRepository(),
		suspectRepo:    repositories.NewLeakageSuspectRepository(),
		reviewRepo:     repositories.NewReviewTaskRepository(),
		repairRepo:     repositories.NewRepairOrderRepository(),
		curveRepo:      repositories.NewWaterUsageCurveRepository(),
		pipelineRepo:   repositories.NewAreaPipelineRepository(),
		conclusionRepo: repositories.NewCloseConclusionRepository(),
		ruleConfigRepo: repositories.NewRuleConfigRepository(),
	}
}

type AreaPriority struct {
	AreaCode     string
	AreaName     string
	Priority     int
	AffectedUsers int
	SuspectLevel int
	RepairCount  int
	Score        float64
}

func (s *CalculationService) CalculateAreaLeakagePriority() ([]AreaPriority, error) {
	areas := make(map[string]*AreaPriority)

	pipelines, _, err := s.pipelineRepo.List(map[string]any{})
	if err != nil {
		return nil, err
	}

	for _, p := range pipelines {
		if _, ok := areas[p.AreaCode]; !ok {
			areas[p.AreaCode] = &AreaPriority{
				AreaCode:     p.AreaCode,
				AreaName:     p.AreaName,
				AffectedUsers: 0,
				SuspectLevel: 0,
				RepairCount:  0,
			}
		}
	}

	suspects, _, err := s.suspectRepo.List(map[string]any{})
	if err != nil {
		return nil, err
	}

	for _, suspect := range suspects {
		if ap, ok := areas[suspect.AreaCode]; ok {
			switch suspect.Level {
			case models.SuspectLevelCritical:
				ap.SuspectLevel += 4
			case models.SuspectLevelHigh:
				ap.SuspectLevel += 3
			case models.SuspectLevelMedium:
				ap.SuspectLevel += 2
			default:
				ap.SuspectLevel += 1
			}
			ap.AffectedUsers++
		}
	}

	orders, _, err := s.repairRepo.List(map[string]any{})
	if err != nil {
		return nil, err
	}

	for _, order := range orders {
		if ap, ok := areas[order.AreaCode]; ok {
			ap.RepairCount++
		}
	}

	var result []AreaPriority
	for _, ap := range areas {
		ap.Score = float64(ap.SuspectLevel*10 + ap.AffectedUsers*5 + ap.RepairCount*3)
		ap.Priority = int(ap.Score)
		result = append(result, *ap)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Score > result[j].Score
	})

	for i := range result {
		result[i].Priority = i + 1
	}

	return result, nil
}

func (s *CalculationService) CalculateDetectionRate(areaCode, startDate, endDate string) (float64, string, error) {
	filter := map[string]any{
		"area_code":  areaCode,
		"start_date": startDate,
		"end_date":   endDate,
	}

	suspects, _, err := s.suspectRepo.List(filter)
	if err != nil {
		return 0, "", err
	}

	if len(suspects) == 0 {
		return 0, "无漏损疑点数据", nil
	}

	highLevelCount := 0
	for _, suspect := range suspects {
		if suspect.Level == models.SuspectLevelHigh || suspect.Level == models.SuspectLevelCritical {
			highLevelCount++
		}
	}

	rate := float64(highLevelCount) / float64(len(suspects)) * 100
	reason := fmt.Sprintf("高严重等级疑点占比: %d/%d", highLevelCount, len(suspects))

	return rate, reason, nil
}

func (s *CalculationService) CalculateCompletionRate(areaCode, startDate, endDate string) (float64, string, error) {
	filter := map[string]any{
		"area_code":  areaCode,
		"start_date": startDate,
		"end_date":   endDate,
	}

	tasks, _, err := s.reviewRepo.List(filter)
	if err != nil {
		return 0, "", err
	}

	if len(tasks) == 0 {
		return 0, "无复核任务数据", nil
	}

	completedCount := 0
	overdueCount := 0
	for _, task := range tasks {
		if task.Status == models.ReviewTaskStatusCompleted {
			completedCount++
		}
		if task.Status == models.ReviewTaskStatusOverdue {
			overdueCount++
		}
	}

	rate := float64(completedCount) / float64(len(tasks)) * 100
	reason := fmt.Sprintf("完成率: %d/%d, 超时数: %d", completedCount, len(tasks), overdueCount)

	return rate, reason, nil
}

func (s *CalculationService) CalculateRecoveryRate(areaCode, startDate, endDate string) (float64, string, error) {
	conclusions, _, err := s.conclusionRepo.List(map[string]any{
		"area_code":  areaCode,
		"status":     "已关闭",
	})
	if err != nil {
		return 0, "", err
	}

	if len(conclusions) == 0 {
		return 0, "无关闭结论数据", nil
	}

	totalRecovery := 0.0
	fullyRecovered := 0
	for _, c := range conclusions {
		totalRecovery += c.RecoveryRate
		if c.RecoveryRate >= 90 {
			fullyRecovered++
		}
	}

	avgRate := totalRecovery / float64(len(conclusions))
	reason := fmt.Sprintf("平均回落率: %.1f%%, 完全回落: %d/%d", avgRate, fullyRecovered, len(conclusions))

	return avgRate, reason, nil
}

type CapacityResult struct {
	AreaCode    string `json:"area_code"`
	AreaName    string `json:"area_name"`
	TotalTasks  int    `json:"total_tasks"`
	ActiveTasks int    `json:"active_tasks"`
	Capacity    float64 `json:"capacity"`
	Warning     bool   `json:"warning"`
}

func (s *CalculationService) CalculateDispatcherCapacity() ([]CapacityResult, error) {
	tasks, _, err := s.reviewRepo.List(map[string]any{})
	if err != nil {
		return nil, err
	}

	handlerTasks := make(map[string]int)
	handlerActiveTasks := make(map[string]int)
	handlerAreas := make(map[string]string)

	for _, task := range tasks {
		handlerTasks[task.Handler]++
		if task.Status != models.ReviewTaskStatusCompleted {
			handlerActiveTasks[task.Handler]++
			handlerAreas[task.Handler] = task.AreaName
		}
	}

	var result []CapacityResult
	maxCapacity := 50.0

	for handler, total := range handlerTasks {
		active := handlerActiveTasks[handler]
		capacity := float64(total-active) / maxCapacity * 100
		if capacity > 100 {
			capacity = 100
		}

		result = append(result, CapacityResult{
			AreaCode:    handler,
			AreaName:    handlerAreas[handler],
			TotalTasks:  total,
			ActiveTasks: active,
			Capacity:    capacity,
			Warning:     active > 10,
		})
	}

	return result, nil
}

type ConflictCheck struct {
	Type        string `json:"type"`
	Entity1     string `json:"entity_1"`
	Entity2     string `json:"entity_2"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
}

func (s *CalculationService) CheckSchedulingConflicts() ([]ConflictCheck, error) {
	tasks, _, err := s.reviewRepo.List(map[string]any{
		"status": "复核中",
	})
	if err != nil {
		return nil, err
	}

	handlerTasks := make(map[string][]*models.ReviewTask)
	for _, task := range tasks {
		handlerTasks[task.Handler] = append(handlerTasks[task.Handler], task)
	}

	var conflicts []ConflictCheck
	for handler, taskList := range handlerTasks {
		if len(taskList) > 1 {
			for i := 0; i < len(taskList); i++ {
				for j := i + 1; j < len(taskList); j++ {
					t1 := taskList[i]
					t2 := taskList[j]

					if t1.WindowEnd.Sub(t2.WindowStart) < 0 || t2.WindowEnd.Sub(t1.WindowStart) < 0 {
						conflicts = append(conflicts, ConflictCheck{
							Type:        "时间窗口重叠",
							Entity1:     t1.TaskCode,
							Entity2:     t2.TaskCode,
							Description: fmt.Sprintf("复核员 %s 有重叠任务", handler),
							Severity:    "高",
						})
					}
				}
			}
		}
	}

	return conflicts, nil
}

type WarningResult struct {
	Type        string `json:"type"`
	AreaCode    string `json:"area_code"`
	AreaName    string `json:"area_name"`
	Message     string `json:"message"`
	Priority    int    `json:"priority"`
}

func (s *CalculationService) GenerateWarnings() ([]WarningResult, error) {
	var warnings []WarningResult

	overdueTasks, _ := s.reviewRepo.FindOverdueTasks()
	for _, task := range overdueTasks {
		if task.OverdueLevel >= 2 {
			warnings = append(warnings, WarningResult{
				Type:     "超时预警",
				AreaCode: task.AreaCode,
				AreaName: task.AreaName,
				Message:  fmt.Sprintf("复核任务 %s 已超时 %d 小时", task.TaskCode, task.OverdueLevel),
				Priority: task.OverdueLevel,
			})
		}
	}

	highRiskCurves, _ := s.curveRepo.GetHighRiskCurves("")
	for _, curve := range highRiskCurves {
		if curve.RiskLevel == models.RiskLevelCritical {
			warnings = append(warnings, WarningResult{
				Type:     "高风险预警",
				AreaCode: curve.AreaCode,
				AreaName: curve.AreaName,
				Message:  fmt.Sprintf("水表 %s 用水曲线异常, 平均消耗 %.1f 吨", curve.MeterName, curve.AvgConsumption),
				Priority: 3,
			})
		}
	}

	suspects, _, _ := s.suspectRepo.List(map[string]any{
		"level": "严重",
	})
	for _, suspect := range suspects {
		warnings = append(warnings, WarningResult{
			Type:     "严重疑点预警",
			AreaCode: suspect.AreaCode,
			AreaName: suspect.AreaName,
			Message:  fmt.Sprintf("严重漏损疑点 %s 未处理", suspect.SuspectCode),
			Priority: 5,
		})
	}

	return warnings, nil
}

func (s *CalculationService) CalculateByType(req *schemas.CalculationRequest) (*schemas.CalculationResult, error) {
	switch req.Type {
	case "detection_rate":
		rate, reason, err := s.CalculateDetectionRate(req.AreaCode, req.StartDate, req.EndDate)
		if err != nil {
			return nil, err
		}
		return &schemas.CalculationResult{
			Type:    "漏损发现率",
			Score:   rate,
			Rank:    0,
			Capacity: rate,
			Warning: rate < 30,
			Reason:  reason,
		}, nil

	case "completion_rate":
		rate, reason, err := s.CalculateCompletionRate(req.AreaCode, req.StartDate, req.EndDate)
		if err != nil {
			return nil, err
		}
		return &schemas.CalculationResult{
			Type:    "复核完成率",
			Score:   rate,
			Rank:    0,
			Capacity: rate,
			Warning: rate < 70,
			Reason:  reason,
		}, nil

	case "recovery_rate":
		rate, reason, err := s.CalculateRecoveryRate(req.AreaCode, req.StartDate, req.EndDate)
		if err != nil {
			return nil, err
		}
		return &schemas.CalculationResult{
			Type:    "维修后回落率",
			Score:   rate,
			Rank:    0,
			Capacity: rate,
			Warning: rate < 60,
			Reason:  reason,
		}, nil

	case "area_priority":
		priorities, err := s.CalculateAreaLeakagePriority()
		if err != nil {
			return nil, err
		}
		details := make(map[string]any)
		details["areas"] = priorities
		return &schemas.CalculationResult{
			Type:    "片区漏损优先级",
			Score:   0,
			Rank:    0,
			Warning: false,
			Reason:  "按影响户数、疑点等级和历史维修次数排序",
			Details: details,
		}, nil

	case "capacity":
		capacities, err := s.CalculateDispatcherCapacity()
		if err != nil {
			return nil, err
		}
		details := make(map[string]any)
		details["dispatchers"] = capacities
		return &schemas.CalculationResult{
			Type:    "调度容量",
			Score:   0,
			Warning: false,
			Reason:  "调度员当前任务负载评估",
			Details: details,
		}, nil

	default:
		return nil, fmt.Errorf("未知的计算类型: %s", req.Type)
	}
}

type StatisticsService struct {
	meterRepo    *repositories.MeterReadingRepository
	suspectRepo  *repositories.LeakageSuspectRepository
	reviewRepo   *repositories.ReviewTaskRepository
	repairRepo   *repositories.RepairOrderRepository
	pipelineRepo *repositories.AreaPipelineRepository
}

func NewStatisticsService() *StatisticsService {
	return &StatisticsService{
		meterRepo:    repositories.NewMeterReadingRepository(),
		suspectRepo:  repositories.NewLeakageSuspectRepository(),
		reviewRepo:   repositories.NewReviewTaskRepository(),
		repairRepo:   repositories.NewRepairOrderRepository(),
		pipelineRepo: repositories.NewAreaPipelineRepository(),
	}
}

func (s *StatisticsService) GetOverall(areaCode string) (*models.Statistics, error) {
	stats := &models.Statistics{}

	meterStats, err := s.meterRepo.GetStatistics(areaCode)
	if err != nil {
		return nil, err
	}
	stats.TotalMeters = meterStats.TotalMeters
	stats.NormalMeters = meterStats.NormalMeters
	stats.SuspiciousMeters = meterStats.SuspiciousMeters

	totalSuspects, pendingSuspects, highLevelSuspects, _ := s.suspectRepo.GetStatistics(areaCode)
	stats.TotalSuspects = totalSuspects
	stats.PendingSuspects = pendingSuspects
	stats.HighLevelSuspects = highLevelSuspects

	totalTasks, overdueTasks, completionRate, _ := s.reviewRepo.GetStatistics(areaCode)
	stats.TotalReviewTasks = totalTasks
	stats.OverdueTasks = overdueTasks
	stats.CompletionRate = completionRate

	totalOrders, pendingOrders, completedOrders, recoveryRate, _ := s.repairRepo.GetStatistics(areaCode)
	stats.TotalRepairOrders = totalOrders
	stats.PendingOrders = pendingOrders
	stats.CompletedOrders = completedOrders
	stats.RecoveryRate = recoveryRate

	pipelineCount, activePipelines, _ := s.pipelineRepo.GetStatistics(areaCode)
	stats.AreaPipelineCount = pipelineCount
	stats.ActivePipelines = activePipelines

	if totalSuspects > 0 {
		stats.DetectionRate = float64(highLevelSuspects) / float64(totalSuspects) * 100
	}

	return stats, nil
}

type ExportService struct {
	meterRepo    *repositories.MeterReadingRepository
	suspectRepo  *repositories.LeakageSuspectRepository
	reviewRepo   *repositories.ReviewTaskRepository
	repairRepo   *repositories.RepairOrderRepository
	curveRepo    *repositories.WaterUsageCurveRepository
	conclusionRepo *repositories.CloseConclusionRepository
}

func NewExportService() *ExportService {
	return &ExportService{
		meterRepo:      repositories.NewMeterReadingRepository(),
		suspectRepo:    repositories.NewLeakageSuspectRepository(),
		reviewRepo:     repositories.NewReviewTaskRepository(),
		repairRepo:     repositories.NewRepairOrderRepository(),
		curveRepo:      repositories.NewWaterUsageCurveRepository(),
		conclusionRepo: repositories.NewCloseConclusionRepository(),
	}
}

func (s *ExportService) Export(exportType, format, areaCode, startDate, endDate string) ([]byte, string, error) {
	filter := map[string]any{
		"area_code":  areaCode,
		"start_date": startDate,
		"end_date":   endDate,
	}

	switch exportType {
	case "meter_readings":
		data, _, err := s.meterRepo.List(filter)
		if err != nil {
			return nil, "", err
		}
		return s.formatAsJSON(data), "meter_readings.json", nil

	case "suspects":
		data, _, err := s.suspectRepo.List(filter)
		if err != nil {
			return nil, "", err
		}
		return s.formatAsJSON(data), "suspects.json", nil

	case "review_tasks":
		data, _, err := s.reviewRepo.List(filter)
		if err != nil {
			return nil, "", err
		}
		return s.formatAsJSON(data), "review_tasks.json", nil

	case "repair_orders":
		data, _, err := s.repairRepo.List(filter)
		if err != nil {
			return nil, "", err
		}
		return s.formatAsJSON(data), "repair_orders.json", nil

	case "water_curves":
		data, _, err := s.curveRepo.List(filter)
		if err != nil {
			return nil, "", err
		}
		return s.formatAsJSON(data), "water_curves.json", nil

	case "conclusions":
		data, _, err := s.conclusionRepo.List(filter)
		if err != nil {
			return nil, "", err
		}
		return s.formatAsJSON(data), "conclusions.json", nil

	default:
		return nil, "", fmt.Errorf("未知的导出类型: %s", exportType)
	}
}

func (s *ExportService) formatAsJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
