package services

import (
	"fmt"
	"leakage-api/src/models"
	"leakage-api/src/repositories"
	"time"

	"github.com/google/uuid"
)

type ReviewTaskService struct {
	repo           *repositories.ReviewTaskRepository
	suspectRepo    *repositories.LeakageSuspectRepository
	ruleConfigRepo *repositories.RuleConfigRepository
}

func NewReviewTaskService() *ReviewTaskService {
	return &ReviewTaskService{
		repo:           repositories.NewReviewTaskRepository(),
		suspectRepo:    repositories.NewLeakageSuspectRepository(),
		ruleConfigRepo: repositories.NewRuleConfigRepository(),
	}
}

func (s *ReviewTaskService) Create(req *struct {
	SuspectID   string
	Handler     string
	WindowHours int
	Priority    int
	Remark      string
}) (*models.ReviewTask, error) {
	suspect, err := s.suspectRepo.FindByID(req.SuspectID)
	if err != nil {
		return nil, fmt.Errorf("漏损疑点不存在: %v", err)
	}

	code := fmt.Sprintf("RF-%s-%d", suspect.AreaCode, time.Now().Unix()%10000)
	now := time.Now()
	windowEnd := now.Add(time.Duration(req.WindowHours) * time.Hour)

	task := &models.ReviewTask{
		ID:             uuid.New().String(),
		TaskCode:       code,
		TaskName:       fmt.Sprintf("复核任务-%s", suspect.SuspectCode),
		SuspectID:      suspect.ID,
		SuspectCode:    suspect.SuspectCode,
		AreaCode:       suspect.AreaCode,
		AreaName:       suspect.AreaName,
		Handler:        req.Handler,
		WindowStart:    now,
		WindowEnd:      windowEnd,
		Status:         models.ReviewTaskStatusPending,
		Priority:       req.Priority,
		OverdueLevel:   0,
		Remark:         req.Remark,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}

	suspect.Status = "已指派"
	suspect.Handler = req.Handler
	suspect.AssignedTime = &now
	s.suspectRepo.Update(suspect)

	return task, nil
}

func (s *ReviewTaskService) UpdateStatus(id string, status models.ReviewTaskStatus, reviewResult, remark string) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if status == models.ReviewTaskStatusCompleted {
		now := time.Now()
		task.Status = status
		task.ReviewResult = reviewResult
		task.CompletedAt = &now
		task.UpdatedAt = now
	} else {
		task.Status = status
		task.Remark = remark
		task.UpdatedAt = time.Now()
	}

	return s.repo.Update(task)
}

func (s *ReviewTaskService) List(filter map[string]any) ([]*models.ReviewTask, int64, error) {
	return s.repo.List(filter)
}

func (s *ReviewTaskService) GetByID(id string) (*models.ReviewTask, error) {
	return s.repo.FindByID(id)
}

func (s *ReviewTaskService) CheckOverdueTasks() ([]*models.ReviewTask, error) {
	overdueTasks, err := s.repo.FindOverdueTasks()
	if err != nil {
		return nil, err
	}

	for _, task := range overdueTasks {
		task.OverdueLevel++
		task.Status = models.ReviewTaskStatusOverdue
		s.repo.Update(task)

		s.suspectRepo.UpdateLevel(task.SuspectID, "高")
	}

	return overdueTasks, nil
}

func (s *ReviewTaskService) AggregateByArea(areaCode, startDate, endDate string) (map[string]int, error) {
	return s.repo.AggregateByArea(areaCode, startDate, endDate)
}

func (s *ReviewTaskService) GetStatistics(areaCode string) (int, int, float64, error) {
	return s.repo.GetStatistics(areaCode)
}

type AreaPipelineService struct {
	repo *repositories.AreaPipelineRepository
}

func NewAreaPipelineService() *AreaPipelineService {
	return &AreaPipelineService{
		repo: repositories.NewAreaPipelineRepository(),
	}
}

func (s *AreaPipelineService) Create(p *models.AreaPipeline) error {
	p.ID = uuid.New().String()
	p.Status = models.PipelineStatusNormal
	p.UpdatedAt = time.Now()
	p.CreatedAt = time.Now()
	return s.repo.Create(p)
}

func (s *AreaPipelineService) CreateBatch(pipelines []*models.AreaPipeline) error {
	now := time.Now()
	for _, p := range pipelines {
		p.ID = uuid.New().String()
		p.Status = models.PipelineStatusNormal
		p.UpdatedAt = now
		p.CreatedAt = now
	}
	return s.repo.CreateBatch(pipelines)
}

func (s *AreaPipelineService) Update(p *models.AreaPipeline) error {
	p.UpdatedAt = time.Now()
	return s.repo.Update(p)
}

func (s *AreaPipelineService) List(filter map[string]any) ([]*models.AreaPipeline, int64, error) {
	return s.repo.List(filter)
}

func (s *AreaPipelineService) GetByID(id string) (*models.AreaPipeline, error) {
	return s.repo.FindByID(id)
}

func (s *AreaPipelineService) UpdateStatus(id string, status models.PipelineStatus) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *AreaPipelineService) Review(id, remark string) error {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if p.Status == models.PipelineStatusLeaking {
		p.Status = models.PipelineStatusRepairing
	} else {
		p.Status = models.PipelineStatusNormal
	}

	p.UpdatedAt = time.Now()
	return s.repo.Update(p)
}

func (s *AreaPipelineService) GetStatistics(areaCode string) (int, int, error) {
	return s.repo.GetStatistics(areaCode)
}

type RepairOrderService struct {
	repo           *repositories.RepairOrderRepository
	suspectRepo    *repositories.LeakageSuspectRepository
	reviewTaskRepo *repositories.ReviewTaskRepository
	curveRepo      *repositories.WaterUsageCurveRepository
	conclusionRepo *repositories.CloseConclusionRepository
}

func NewRepairOrderService() *RepairOrderService {
	return &RepairOrderService{
		repo:           repositories.NewRepairOrderRepository(),
		suspectRepo:    repositories.NewLeakageSuspectRepository(),
		reviewTaskRepo: repositories.NewReviewTaskRepository(),
		curveRepo:      repositories.NewWaterUsageCurveRepository(),
		conclusionRepo: repositories.NewCloseConclusionRepository(),
	}
}

func (s *RepairOrderService) Create(req *struct {
	SuspectID    string
	ReviewTaskID string
	AreaCode     string
	AreaName     string
	Address      string
	Handler      string
	HandlerPhone string
	Priority     int
	Remark       string
}) (*models.RepairOrder, error) {
	suspect, err := s.suspectRepo.FindByID(req.SuspectID)
	if err != nil {
		return nil, fmt.Errorf("漏损疑点不存在: %v", err)
	}

	code := fmt.Sprintf("RP-%s-%d", req.AreaCode, time.Now().Unix()%10000)
	now := time.Now()

	order := &models.RepairOrder{
		ID:             uuid.New().String(),
		OrderCode:     code,
		OrderName:     fmt.Sprintf("派修单-%s", suspect.SuspectCode),
		SuspectID:     suspect.ID,
		SuspectCode:   suspect.SuspectCode,
		ReviewTaskID:  req.ReviewTaskID,
		AreaCode:      req.AreaCode,
		AreaName:      req.AreaName,
		Address:       req.Address,
		Status:        models.RepairOrderStatusPending,
		Handler:       req.Handler,
		HandlerPhone:  req.HandlerPhone,
		Priority:      req.Priority,
		Remark:        req.Remark,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(order); err != nil {
		return nil, err
	}

	return order, nil
}

func (s *RepairOrderService) UpdateStatus(id string, status models.RepairOrderStatus, remark string) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	order.Status = status
	order.Remark = remark
	order.UpdatedAt = time.Now()

	if status == models.RepairOrderStatusCompleted {
		now := time.Now()
		order.CompletedAt = &now
		s.checkAndCreateSecondReview(order)
	}

	return s.repo.Update(order)
}

func (s *RepairOrderService) checkAndCreateSecondReview(order *models.RepairOrder) {
	curves, _ := s.curveRepo.FindByMeterCode(order.SuspectCode)
	if len(curves) == 0 {
		return
	}

	curve := curves[0]
	if curve.Conclusion != "已回落" && curve.AvgConsumption > 10 {
		conclusion := &models.CloseConclusion{
			ID:              uuid.New().String(),
			BatchCode:       fmt.Sprintf("SC-%d", time.Now().Unix()%10000),
			BatchName:       "维修后未回落-二次复核",
			SuspectID:       order.SuspectID,
			SuspectCode:     order.SuspectCode,
			ReviewTaskID:    order.ReviewTaskID,
			OrderID:         order.ID,
			AreaCode:        order.AreaCode,
			AreaName:        order.AreaName,
			Status:          "待处理",
			Conclusion:      "需要二次复核",
			Reason:          "维修后读数未回落",
			RecoveryRate:    curve.AvgConsumption,
			IsSecondReview:  true,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		s.conclusionRepo.Create(conclusion)
	}
}

func (s *RepairOrderService) List(filter map[string]any) ([]*models.RepairOrder, int64, error) {
	return s.repo.List(filter)
}

func (s *RepairOrderService) GetByID(id string) (*models.RepairOrder, error) {
	return s.repo.FindByID(id)
}

func (s *RepairOrderService) GetHistory(suspectID string) ([]*models.RepairOrder, error) {
	return s.repo.GetHistory(suspectID)
}

func (s *RepairOrderService) GetStatistics(areaCode string) (int, int, int, float64, error) {
	return s.repo.GetStatistics(areaCode)
}
