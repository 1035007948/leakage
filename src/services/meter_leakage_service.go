package services

import (
	"fmt"
	"leakage-api/src/models"
	"leakage-api/src/repositories"
	"math"
	"time"

	"github.com/google/uuid"
)

type MeterReadingService struct {
	repo *repositories.MeterReadingRepository
}

func NewMeterReadingService() *MeterReadingService {
	return &MeterReadingService{
		repo: repositories.NewMeterReadingRepository(),
	}
}

func (s *MeterReadingService) Create(req *struct {
	MeterCode string
	MeterName string
	AreaCode  string
	AreaName  string
	Reading   float64
}) (*models.MeterReading, error) {
	prev, _ := s.repo.FindByMeterCode(req.MeterCode)
	prevReading := 0.0
	if prev != nil {
		prevReading = prev.Reading
	}

	consumption := req.Reading - prevReading
	isSuspicious := false
	suspiciousReason := ""

	increaseRate := 0.0
	if prevReading > 0 {
		increaseRate = (consumption / prevReading) * 100
	}

	if increaseRate > 50 || consumption > 100 {
		isSuspicious = true
		suspiciousReason = fmt.Sprintf("读数突增比例: %.1f%%, 消耗量: %.1f吨", increaseRate, consumption)
	}

	now := time.Now()
	m := &models.MeterReading{
		ID:               uuid.New().String(),
		MeterCode:        req.MeterCode,
		MeterName:        req.MeterName,
		AreaCode:         req.AreaCode,
		AreaName:         req.AreaName,
		Reading:          req.Reading,
		PrevReading:      prevReading,
		Consumption:      consumption,
		Status:           models.MeterStatusNormal,
		IsSuspicious:     isSuspicious,
		SuspiciousReason: suspiciousReason,
		ReadingTime:      now,
		UpdatedAt:        now,
		CreatedAt:        now,
	}

	if isSuspicious {
		m.Status = models.MeterStatusWarning
	}

	if err := s.repo.Create(m); err != nil {
		return nil, err
	}

	return m, nil
}

func (s *MeterReadingService) Update(id string, reading float64) (*models.MeterReading, error) {
	m, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	consumption := reading - m.PrevReading
	m.Consumption = consumption
	m.Reading = reading
	m.UpdatedAt = time.Now()

	if err := s.repo.Update(m); err != nil {
		return nil, err
	}

	return m, nil
}

func (s *MeterReadingService) List(filter map[string]any) ([]*models.MeterReading, int64, error) {
	return s.repo.List(filter)
}

func (s *MeterReadingService) GetByID(id string) (*models.MeterReading, error) {
	return s.repo.FindByID(id)
}

func (s *MeterReadingService) UpdateStatus(id string, status models.MeterStatus) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *MeterReadingService) GetStatistics(areaCode string) (*models.Statistics, error) {
	return s.repo.GetStatistics(areaCode)
}

type LeakageSuspectService struct {
	repo              *repositories.LeakageSuspectRepository
	meterReadingRepo  *repositories.MeterReadingRepository
	reviewTaskRepo    *repositories.ReviewTaskRepository
}

func NewLeakageSuspectService() *LeakageSuspectService {
	return &LeakageSuspectService{
		repo:             repositories.NewLeakageSuspectRepository(),
		meterReadingRepo: repositories.NewMeterReadingRepository(),
		reviewTaskRepo:   repositories.NewReviewTaskRepository(),
	}
}

func (s *LeakageSuspectService) CalculateSuspiciousScore(increaseRate, nightMinFlow, adjacentDiff float64) float64 {
	score := 0.0

	if increaseRate > 100 {
		score += 50
	} else if increaseRate > 50 {
		score += 30
	} else if increaseRate > 30 {
		score += 20
	} else if increaseRate > 10 {
		score += 10
	}

	if nightMinFlow > 5 {
		score += 30
	} else if nightMinFlow > 2 {
		score += 20
	} else if nightMinFlow > 0.5 {
		score += 10
	}

	if adjacentDiff > 50 {
		score += 20
	} else if adjacentDiff > 20 {
		score += 10
	} else if adjacentDiff > 10 {
		score += 5
	}

	return math.Min(score, 100)
}

func (s *LeakageSuspectService) DetermineLevel(score float64) models.SuspectLevel {
	switch {
	case score >= 80:
		return models.SuspectLevelCritical
	case score >= 60:
		return models.SuspectLevelHigh
	case score >= 30:
		return models.SuspectLevelMedium
	default:
		return models.SuspectLevelLow
	}
}

func (s *LeakageSuspectService) CreateFromMeter(meterCode string) (*models.LeakageSuspect, error) {
	meter, err := s.meterReadingRepo.FindByMeterCode(meterCode)
	if err != nil {
		return nil, fmt.Errorf("水表不存在: %v", err)
	}

	if !meter.IsSuspicious {
		return nil, fmt.Errorf("水表读数无异常")
	}

	code := fmt.Sprintf("LY-%s-%d", meter.AreaCode, time.Now().Unix()%10000)
	now := time.Now()
	suspect := &models.LeakageSuspect{
		ID:               uuid.New().String(),
		SuspectCode:      code,
		SuspectName:      fmt.Sprintf("%s漏损疑点", meter.MeterName),
		MeterCode:        meter.MeterCode,
		MeterName:        meter.MeterName,
		AreaCode:         meter.AreaCode,
		AreaName:         meter.AreaName,
		Level:            models.SuspectLevelLow,
		Status:           "待复核",
		IncreaseRate:     0,
		NightMinFlow:     0,
		AdjacentDiff:     0,
		SuspiciousScore:  meter.Consumption,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if meter.SuspiciousReason != "" {
		suspect.SuspiciousScore = s.CalculateSuspiciousScore(30, 1.5, 15)
		suspect.Level = s.DetermineLevel(suspect.SuspiciousScore)
	}

	if err := s.repo.Create(suspect); err != nil {
		return nil, err
	}

	return suspect, nil
}

func (s *LeakageSuspectService) List(filter map[string]any) ([]*models.LeakageSuspect, int64, error) {
	return s.repo.List(filter)
}

func (s *LeakageSuspectService) GetByID(id string) (*models.LeakageSuspect, error) {
	return s.repo.FindByID(id)
}

func (s *LeakageSuspectService) UpdateStatus(id string, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *LeakageSuspectService) GetStatistics(areaCode string) (int, int, int, error) {
	return s.repo.GetStatistics(areaCode)
}
