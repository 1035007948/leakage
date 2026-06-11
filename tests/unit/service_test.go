package unit

import (
	"leakage-api/src/models"
	"leakage-api/src/services"
	"testing"
)

func TestCalculateSuspiciousScore(t *testing.T) {
	service := services.NewLeakageSuspectService()

	tests := []struct {
		name         string
		increaseRate float64
		nightMinFlow float64
		adjacentDiff float64
		minScore     float64
	}{
		{"High all indicators", 120.0, 8.0, 60.0, 80.0},
		{"Medium all indicators", 40.0, 3.0, 25.0, 30.0},
		{"Low all indicators", 5.0, 0.3, 5.0, 0.0},
		{"High increase rate only", 110.0, 0.5, 5.0, 50.0},
		{"High night min flow only", 5.0, 6.0, 5.0, 30.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := service.CalculateSuspiciousScore(tt.increaseRate, tt.nightMinFlow, tt.adjacentDiff)
			if score < tt.minScore {
				t.Errorf("expected score >= %f, got %f", tt.minScore, score)
			}
			if score > 100 {
				t.Errorf("score should not exceed 100, got %f", score)
			}
		})
	}
}

func TestDetermineLevel(t *testing.T) {
	service := services.NewLeakageSuspectService()

	tests := []struct {
		name       string
		score      float64
		expected   models.SuspectLevel
	}{
		{"Critical level", 85.0, models.SuspectLevelCritical},
		{"High level", 70.0, models.SuspectLevelHigh},
		{"Medium level", 40.0, models.SuspectLevelMedium},
		{"Low level", 15.0, models.SuspectLevelLow},
		{"Edge case critical", 80.0, models.SuspectLevelCritical},
		{"Edge case high", 60.0, models.SuspectLevelHigh},
		{"Edge case medium", 30.0, models.SuspectLevelMedium},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level := service.DetermineLevel(tt.score)
			if level != tt.expected {
				t.Errorf("expected level %s, got %s", tt.expected, level)
			}
		})
	}
}

func TestMeterStatusConstants(t *testing.T) {
	statuses := []models.MeterStatus{
		models.MeterStatusNormal,
		models.MeterStatusAbnormal,
		models.MeterStatusWarning,
		models.MeterStatusOffline,
	}

	expectedValues := []string{"正常", "异常", "预警", "离线"}

	for i, status := range statuses {
		if string(status) != expectedValues[i] {
			t.Errorf("expected status %s, got %s", expectedValues[i], status)
		}
	}
}

func TestPipelineStatusConstants(t *testing.T) {
	statuses := []models.PipelineStatus{
		models.PipelineStatusNormal,
		models.PipelineStatusLeaking,
		models.PipelineStatusRepairing,
		models.PipelineStatusBlocked,
	}

	expectedValues := []string{"正常", "漏水中", "维修中", "阻塞"}

	for i, status := range statuses {
		if string(status) != expectedValues[i] {
			t.Errorf("expected status %s, got %s", expectedValues[i], status)
		}
	}
}

func TestReviewTaskStatusConstants(t *testing.T) {
	statuses := []models.ReviewTaskStatus{
		models.ReviewTaskStatusPending,
		models.ReviewTaskStatusAssigned,
		models.ReviewTaskStatusOngoing,
		models.ReviewTaskStatusOverdue,
		models.ReviewTaskStatusCompleted,
	}

	expectedValues := []string{"待复核", "已指派", "复核中", "已超时", "已完成"}

	for i, status := range statuses {
		if string(status) != expectedValues[i] {
			t.Errorf("expected status %s, got %s", expectedValues[i], status)
		}
	}
}

func TestRepairOrderStatusConstants(t *testing.T) {
	statuses := []models.RepairOrderStatus{
		models.RepairOrderStatusPending,
		models.RepairOrderStatusAssigned,
		models.RepairOrderStatusAccepted,
		models.RepairOrderStatusCompleted,
		models.RepairOrderStatusClosed,
	}

	expectedValues := []string{"待派修", "已指派", "已接单", "已完成", "已关闭"}

	for i, status := range statuses {
		if string(status) != expectedValues[i] {
			t.Errorf("expected status %s, got %s", expectedValues[i], status)
		}
	}
}

func TestRiskLevelConstants(t *testing.T) {
	levels := []models.RiskLevel{
		models.RiskLevelLow,
		models.RiskLevelMedium,
		models.RiskLevelHigh,
		models.RiskLevelCritical,
	}

	expectedValues := []string{"低", "中", "高", "严重"}

	for i, level := range levels {
		if string(level) != expectedValues[i] {
			t.Errorf("expected level %s, got %s", expectedValues[i], level)
		}
	}
}

func TestCloseConclusionStatusConstants(t *testing.T) {
	statuses := []models.CloseConclusionStatus{
		models.CloseConclusionStatusPending,
		models.CloseConclusionStatusApproved,
		models.CloseConclusionStatusRejected,
		models.CloseConclusionStatusClosed,
	}

	expectedValues := []string{"待处理", "已确认", "已驳回", "已关闭"}

	for i, status := range statuses {
		if string(status) != expectedValues[i] {
			t.Errorf("expected status %s, got %s", expectedValues[i], status)
		}
	}
}
