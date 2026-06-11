package services

import (
	"leakage-api/src/models"
	"leakage-api/src/repositories"
	"time"

	"github.com/google/uuid"
)

type WaterUsageCurveService struct {
	repo *repositories.WaterUsageCurveRepository
}

func NewWaterUsageCurveService() *WaterUsageCurveService {
	return &WaterUsageCurveService{
		repo: repositories.NewWaterUsageCurveRepository(),
	}
}

func (s *WaterUsageCurveService) Create(c *models.WaterUsageCurve) error {
	c.ID = uuid.New().String()
	c.UpdatedAt = time.Now()
	c.CreatedAt = time.Now()
	return s.repo.Create(c)
}

func (s *WaterUsageCurveService) Update(c *models.WaterUsageCurve) error {
	c.UpdatedAt = time.Now()
	return s.repo.Update(c)
}

func (s *WaterUsageCurveService) List(filter map[string]any) ([]*models.WaterUsageCurve, int64, error) {
	return s.repo.List(filter)
}

func (s *WaterUsageCurveService) GetByID(id string) (*models.WaterUsageCurve, error) {
	return s.repo.FindByID(id)
}

func (s *WaterUsageCurveService) GetByMeterCode(meterCode string) ([]*models.WaterUsageCurve, error) {
	return s.repo.FindByMeterCode(meterCode)
}

func (s *WaterUsageCurveService) ProcessConclusion(id, conclusion string) error {
	return s.repo.UpdateConclusion(id, conclusion)
}

func (s *WaterUsageCurveService) GetHighRisk() ([]*models.WaterUsageCurve, error) {
	return s.repo.GetHighRiskCurves("")
}

type CloseConclusionService struct {
	repo        *repositories.CloseConclusionRepository
	suspectRepo *repositories.LeakageSuspectRepository
}

func NewCloseConclusionService() *CloseConclusionService {
	return &CloseConclusionService{
		repo:        repositories.NewCloseConclusionRepository(),
		suspectRepo: repositories.NewLeakageSuspectRepository(),
	}
}

func (s *CloseConclusionService) Create(c *models.CloseConclusion) error {
	c.ID = uuid.New().String()
	c.Status = models.CloseConclusionStatusPending
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	return s.repo.Create(c)
}

func (s *CloseConclusionService) Update(c *models.CloseConclusion) error {
	c.UpdatedAt = time.Now()
	return s.repo.Update(c)
}

func (s *CloseConclusionService) List(filter map[string]any) ([]*models.CloseConclusion, int64, error) {
	return s.repo.List(filter)
}

func (s *CloseConclusionService) GetByID(id string) (*models.CloseConclusion, error) {
	return s.repo.FindByID(id)
}

func (s *CloseConclusionService) Process(id string, status models.CloseConclusionStatus, approvedBy string) error {
	conclusion, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	conclusion.Status = status
	conclusion.ApprovedBy = approvedBy
	now := time.Now()
	conclusion.ApprovedAt = &now
	conclusion.UpdatedAt = now

	if err := s.repo.Update(conclusion); err != nil {
		return err
	}

	if status == models.CloseConclusionStatusClosed {
		s.suspectRepo.UpdateStatus(conclusion.SuspectID, "已关闭")
	}

	return nil
}

func (s *CloseConclusionService) CreateSecondReview(id, remark string) error {
	conclusion, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if conclusion.RecoveryRate < 80 {
		return s.repo.CreateSecondReview(id, remark)
	}

	return nil
}

func (s *CloseConclusionService) GetBySuspectID(suspectID string) ([]*models.CloseConclusion, error) {
	return s.repo.GetBySuspectID(suspectID)
}

type RuleConfigService struct {
	repo *repositories.RuleConfigRepository
}

func NewRuleConfigService() *RuleConfigService {
	return &RuleConfigService{
		repo: repositories.NewRuleConfigRepository(),
	}
}

func (s *RuleConfigService) GetAll() ([]*models.RuleConfig, error) {
	return s.repo.List()
}

func (s *RuleConfigService) GetByID(id string) (*models.RuleConfig, error) {
	return s.repo.FindByID(id)
}

func (s *RuleConfigService) GetByCode(code string) (*models.RuleConfig, error) {
	return s.repo.FindByCode(code)
}

func (s *RuleConfigService) UpdateEnabled(id string, enabled bool) error {
	return s.repo.UpdateEnabled(id, enabled)
}

func (s *RuleConfigService) UpdateParams(id, params string) error {
	return s.repo.UpdateParams(id, params)
}

func (s *RuleConfigService) Create(cfg *models.RuleConfig) error {
	cfg.ID = uuid.New().String()
	cfg.UpdatedAt = time.Now()
	return s.repo.Create(cfg)
}

func (s *RuleConfigService) Update(cfg *models.RuleConfig) error {
	cfg.UpdatedAt = time.Now()
	return s.repo.Update(cfg)
}

type AuditLogService struct {
	repo *repositories.AuditLogRepository
}

func NewAuditLogService() *AuditLogService {
	return &AuditLogService{
		repo: repositories.NewAuditLogRepository(),
	}
}

func (s *AuditLogService) Log(entityType, entityID, action, operator, changes, remark string) error {
	log := &models.AuditLog{
		ID:         uuid.New().String(),
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		Operator:   operator,
		Changes:    changes,
		Remark:     remark,
		CreatedAt:  time.Now(),
	}
	return s.repo.Create(log)
}

func (s *AuditLogService) List(filter map[string]any) ([]*models.AuditLog, int64, error) {
	return s.repo.List(filter)
}

func (s *AuditLogService) GetByEntity(entityType, entityID string) ([]*models.AuditLog, error) {
	return s.repo.GetByEntity(entityType, entityID)
}
