package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"

	"leakage-api/src/api/routes"
	"leakage-api/src/database"
	"leakage-api/src/seed"

	"github.com/gofiber/fiber/v2"
)

var testApp *fiber.App

func setupTestApp() {
	testApp = fiber.New()
	routes.SetupRoutes(testApp)
}

func TestMain(m *testing.M) {
	if err := database.InitDB("./test_leakage.db"); err != nil {
		fmt.Printf("Failed to initialize test database: %v", err)
		os.Exit(1)
	}
	defer database.CloseDB()

	if err := database.RunMigrations(); err != nil {
		fmt.Printf("Failed to run migrations: %v", err)
		os.Exit(1)
	}

	if err := seed.SeedDatabase(); err != nil {
		fmt.Printf("Failed to seed database: %v", err)
		os.Exit(1)
	}

	testApp = fiber.New()
	routes.SetupRoutes(testApp)

	os.Exit(m.Run())
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test health endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListMeterReadings(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/meter-readings/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test meter readings list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListLeakageSuspects(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/leakage-suspects/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test leakage suspects list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListAreaPipelines(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/area-pipelines/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test area pipelines list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListReviewTasks(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/review-tasks/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test review tasks list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListRepairOrders(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/repair-orders/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test repair orders list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListWaterCurves(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/water-curves/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test water curves list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestListRuleConfigs(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/rules/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test rules list: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestGetStatistics(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/statistics/overall", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test statistics: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestCalculationEndpoint(t *testing.T) {
	body := map[string]string{
		"type":      "detection_rate",
		"area_code": "A001",
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/api/v1/calculate/", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test calculation endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestGetAreaPriority(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/calculate/area-priority", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test area priority: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestGetWarnings(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/calculate/warnings", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test warnings: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestAuditLogs(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/audit/", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test audit logs: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestExportEndpoint(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/export/?type=meter_readings", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test export endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestFilterMeterReadingsByArea(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/meter-readings/?area_code=A001", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test filter meter readings: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestFilterSuspectsByLevel(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/leakage-suspects/?level=高", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test filter suspects: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestFilterReviewTasksByStatus(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/review-tasks/?status=待复核", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test filter review tasks: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestHighRiskCurves(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/water-curves/high-risk", nil)
	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("Failed to test high risk curves: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}
