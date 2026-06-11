package seed

import (
	"leakage-api/src/database"
	"log"
	"time"

	"github.com/google/uuid"
)

type SeedData struct {
	MeterReadings      []map[string]any
	AreaPipelines      []map[string]any
	LeakageSuspects    []map[string]any
	ReviewTasks        []map[string]any
	RepairOrders       []map[string]any
	WaterUsageCurves   []map[string]any
	CloseConclusions   []map[string]any
	RuleConfigs        []map[string]any
}

func GetSeedData() *SeedData {
	now := time.Now()
	hourAgo := now.Add(-1 * time.Hour)
	dayAgo := now.AddDate(0, 0, -1)
	weekAgo := now.AddDate(0, 0, -7)
	monthAgo := now.AddDate(0, -1, 0)

	return &SeedData{
		MeterReadings: []map[string]any{
			{"id": uuid.New().String(), "meter_code": "M-A001-001", "meter_name": "东区一期1号楼水表", "area_code": "A001", "area_name": "东区一期", "reading": 1250.5, "prev_reading": 1200.3, "consumption": 50.2, "status": "正常", "is_suspicious": 0, "reading_time": hourAgo},
			{"id": uuid.New().String(), "meter_code": "M-A001-002", "meter_name": "东区一期2号楼水表", "area_code": "A001", "area_name": "东区一期", "reading": 890.3, "prev_reading": 850.1, "consumption": 40.2, "status": "正常", "is_suspicious": 0, "reading_time": hourAgo},
			{"id": uuid.New().String(), "meter_code": "M-A001-003", "meter_name": "东区一期3号楼水表", "area_code": "A001", "area_name": "东区一期", "reading": 2100.8, "prev_reading": 1900.5, "consumption": 200.3, "status": "预警", "is_suspicious": 1, "suspicious_reason": "读数突增比例: 10.5%, 消耗量: 200.3吨", "reading_time": hourAgo},
			{"id": uuid.New().String(), "meter_code": "M-A002-001", "meter_name": "西区二期1号楼水表", "area_code": "A002", "area_name": "西区二期", "reading": 1560.2, "prev_reading": 1500.0, "consumption": 60.2, "status": "正常", "is_suspicious": 0, "reading_time": hourAgo},
			{"id": uuid.New().String(), "meter_code": "M-A002-002", "meter_name": "西区二期2号楼水表", "area_code": "A002", "area_name": "西区二期", "reading": 3200.5, "prev_reading": 2800.0, "consumption": 400.5, "status": "预警", "is_suspicious": 1, "suspicious_reason": "读数突增比例: 14.3%, 消耗量: 400.5吨", "reading_time": hourAgo},
			{"id": uuid.New().String(), "meter_code": "M-A003-001", "meter_name": "南区三期1号楼水表", "area_code": "A003", "area_name": "南区三期", "reading": 980.4, "prev_reading": 970.2, "consumption": 10.2, "status": "正常", "is_suspicious": 0, "reading_time": dayAgo},
			{"id": uuid.New().String(), "meter_code": "M-A003-002", "meter_name": "南区三期2号楼水表", "area_code": "A003", "area_name": "南区三期", "reading": 1750.6, "prev_reading": 1600.3, "consumption": 150.3, "status": "预警", "is_suspicious": 1, "suspicious_reason": "读数突增比例: 9.4%, 消耗量: 150.3吨", "reading_time": dayAgo},
			{"id": uuid.New().String(), "meter_code": "M-A004-001", "meter_name": "北区四期1号楼水表", "area_code": "A004", "area_name": "北区四期", "reading": 2100.0, "prev_reading": 2050.5, "consumption": 49.5, "status": "正常", "is_suspicious": 0, "reading_time": dayAgo},
			{"id": uuid.New().String(), "meter_code": "M-A004-002", "meter_name": "北区四期2号楼水表", "area_code": "A004", "area_name": "北区四期", "reading": 890.2, "prev_reading": 880.0, "consumption": 10.2, "status": "正常", "is_suspicious": 0, "reading_time": dayAgo},
			{"id": uuid.New().String(), "meter_code": "M-A005-001", "meter_name": "中心区五期1号楼水表", "area_code": "A005", "area_name": "中心区五期", "reading": 3500.8, "prev_reading": 3200.2, "consumption": 300.6, "status": "预警", "is_suspicious": 1, "suspicious_reason": "读数突增比例: 9.4%, 消耗量: 300.6吨", "reading_time": weekAgo},
		},
		AreaPipelines: []map[string]any{
			{"id": uuid.New().String(), "pipeline_code": "P-A001-001", "pipeline_name": "东区一期主管线", "area_code": "A001", "area_name": "东区一期", "status": "正常", "length": 500.5, "material": "PE", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A001-002", "pipeline_name": "东区一期支管线1", "area_code": "A001", "area_name": "东区一期", "status": "正常", "length": 120.3, "material": "PPR", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A001-003", "pipeline_name": "东区一期支管线2", "area_code": "A001", "area_name": "东区一期", "status": "漏水中", "length": 80.5, "material": "PPR", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A002-001", "pipeline_name": "西区二期主管线", "area_code": "A002", "area_name": "西区二期", "status": "正常", "length": 650.8, "material": "PE", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A002-002", "pipeline_name": "西区二期支管线1", "area_code": "A002", "area_name": "西区二期", "status": "维修中", "length": 95.2, "material": "PPR", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A003-001", "pipeline_name": "南区三期主管线", "area_code": "A003", "area_name": "南区三期", "status": "正常", "length": 420.0, "material": "PE", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A004-001", "pipeline_name": "北区四期主管线", "area_code": "A004", "area_name": "北区四期", "status": "正常", "length": 380.5, "material": "PE", "installed_date": monthAgo},
			{"id": uuid.New().String(), "pipeline_code": "P-A005-001", "pipeline_name": "中心区五期主管线", "area_code": "A005", "area_name": "中心区五期", "status": "正常", "length": 800.0, "material": "球墨铸铁", "installed_date": monthAgo},
		},
		LeakageSuspects: []map[string]any{
			{"id": uuid.New().String(), "suspect_code": "LY-A001-1001", "suspect_name": "东区一期3号楼漏损疑点", "meter_code": "M-A001-003", "meter_name": "东区一期3号楼水表", "area_code": "A001", "area_name": "东区一期", "level": "高", "status": "待复核", "handler": "张三", "handler_phone": "13800138001", "increase_rate": 10.5, "night_min_flow": 3.2, "adjacent_diff": 25.0, "suspicious_score": 65.0, "assigned_time": hourAgo, "created_at": hourAgo},
			{"id": uuid.New().String(), "suspect_code": "LY-A002-1001", "suspect_name": "西区二期2号楼漏损疑点", "meter_code": "M-A002-002", "meter_name": "西区二期2号楼水表", "area_code": "A002", "area_name": "西区二期", "level": "严重", "status": "待复核", "handler": "李四", "handler_phone": "13800138002", "increase_rate": 14.3, "night_min_flow": 6.5, "adjacent_diff": 45.0, "suspicious_score": 88.0, "assigned_time": hourAgo, "created_at": hourAgo},
			{"id": uuid.New().String(), "suspect_code": "LY-A003-1001", "suspect_name": "南区三期2号楼漏损疑点", "meter_code": "M-A003-002", "meter_name": "南区三期2号楼水表", "area_code": "A003", "area_name": "南区三期", "level": "中", "status": "已指派", "handler": "王五", "handler_phone": "13800138003", "increase_rate": 9.4, "night_min_flow": 2.1, "adjacent_diff": 18.0, "suspicious_score": 42.0, "assigned_time": dayAgo, "created_at": dayAgo},
			{"id": uuid.New().String(), "suspect_code": "LY-A001-1002", "suspect_name": "东区一期5号楼漏损疑点", "meter_code": "M-A001-005", "meter_name": "东区一期5号楼水表", "area_code": "A001", "area_name": "东区一期", "level": "低", "status": "已完成", "handler": "张三", "handler_phone": "13800138001", "increase_rate": 5.2, "night_min_flow": 0.8, "adjacent_diff": 8.0, "suspicious_score": 25.0, "assigned_time": weekAgo, "completed_time": dayAgo, "created_at": weekAgo},
			{"id": uuid.New().String(), "suspect_code": "LY-A005-1001", "suspect_name": "中心区五期1号楼漏损疑点", "meter_code": "M-A005-001", "meter_name": "中心区五期1号楼水表", "area_code": "A005", "area_name": "中心区五期", "level": "严重", "status": "待复核", "handler": "赵六", "handler_phone": "13800138006", "increase_rate": 18.5, "night_min_flow": 8.2, "adjacent_diff": 65.0, "suspicious_score": 95.0, "assigned_time": dayAgo, "created_at": dayAgo},
			{"id": uuid.New().String(), "suspect_code": "LY-A004-1001", "suspect_name": "北区四期3号楼漏损疑点", "meter_code": "M-A004-003", "meter_name": "北区四期3号楼水表", "area_code": "A004", "area_name": "北区四期", "level": "中", "status": "已指派", "handler": "钱七", "handler_phone": "13800138007", "increase_rate": 7.8, "night_min_flow": 1.5, "adjacent_diff": 12.0, "suspicious_score": 38.0, "assigned_time": weekAgo, "created_at": weekAgo},
		},
		ReviewTasks: []map[string]any{
			{"id": uuid.New().String(), "task_code": "RF-A001-1001", "task_name": "复核任务-LY-A001-1001", "suspect_id": "", "suspect_code": "LY-A001-1001", "area_code": "A001", "area_name": "东区一期", "handler": "张三", "window_start": hourAgo, "window_end": now.Add(23 * time.Hour), "status": "待复核", "priority": 3, "overdue_level": 0, "remark": "紧急", "created_at": hourAgo},
			{"id": uuid.New().String(), "task_code": "RF-A002-1001", "task_name": "复核任务-LY-A002-1001", "suspect_id": "", "suspect_code": "LY-A002-1001", "area_code": "A002", "area_name": "西区二期", "handler": "李四", "window_start": hourAgo, "window_end": now.Add(23 * time.Hour), "status": "待复核", "priority": 5, "overdue_level": 0, "remark": "严重漏损", "created_at": hourAgo},
			{"id": uuid.New().String(), "task_code": "RF-A003-1001", "task_name": "复核任务-LY-A003-1001", "suspect_id": "", "suspect_code": "LY-A003-1001", "area_code": "A003", "area_name": "南区三期", "handler": "王五", "window_start": dayAgo, "window_end": dayAgo.Add(24 * time.Hour), "status": "已超时", "priority": 2, "overdue_level": 1, "remark": "", "created_at": dayAgo},
			{"id": uuid.New().String(), "task_code": "RF-A001-1002", "task_name": "复核任务-LY-A001-1002", "suspect_id": "", "suspect_code": "LY-A001-1002", "area_code": "A001", "area_name": "东区一期", "handler": "张三", "window_start": weekAgo, "window_end": dayAgo, "status": "已完成", "priority": 1, "overdue_level": 0, "remark": "已完成复核", "review_result": "确认漏损", "completed_at": dayAgo, "created_at": weekAgo},
			{"id": uuid.New().String(), "task_code": "RF-A005-1001", "task_name": "复核任务-LY-A005-1001", "suspect_id": "", "suspect_code": "LY-A005-1001", "area_code": "A005", "area_name": "中心区五期", "handler": "赵六", "window_start": dayAgo, "window_end": now.Add(24 * time.Hour), "status": "已指派", "priority": 5, "overdue_level": 0, "remark": "最高优先级", "created_at": dayAgo},
			{"id": uuid.New().String(), "task_code": "RF-A004-1001", "task_name": "复核任务-LY-A004-1001", "suspect_id": "", "suspect_code": "LY-A004-1001", "area_code": "A004", "area_name": "北区四期", "handler": "钱七", "window_start": weekAgo, "window_end": dayAgo.Add(12 * time.Hour), "status": "已超时", "priority": 2, "overdue_level": 2, "remark": "超时未处理", "created_at": weekAgo},
		},
		RepairOrders: []map[string]any{
			{"id": uuid.New().String(), "order_code": "RP-A001-1001", "order_name": "派修单-LY-A001-1001", "suspect_id": "", "suspect_code": "LY-A001-1001", "review_task_id": "", "area_code": "A001", "area_name": "东区一期", "address": "东区一期3号楼", "status": "待派修", "handler": "维修工甲", "handler_phone": "13900139001", "priority": 3, "remark": "待调度派工", "created_at": hourAgo},
			{"id": uuid.New().String(), "order_code": "RP-A002-1001", "order_name": "派修单-LY-A002-1001", "suspect_id": "", "suspect_code": "LY-A002-1001", "review_task_id": "", "area_code": "A002", "area_name": "西区二期", "address": "西区二期2号楼", "status": "已指派", "handler": "维修工乙", "handler_phone": "13900139002", "priority": 5, "remark": "紧急维修", "assigned_time": hourAgo, "created_at": hourAgo},
			{"id": uuid.New().String(), "order_code": "RP-A003-1001", "order_name": "派修单-LY-A003-1001", "suspect_id": "", "suspect_code": "LY-A003-1001", "review_task_id": "", "area_code": "A003", "area_name": "南区三期", "address": "南区三期2号楼", "status": "已完成", "handler": "维修工丙", "handler_phone": "13900139003", "priority": 2, "remark": "维修完成", "assigned_time": weekAgo, "completed_at": dayAgo, "created_at": weekAgo},
			{"id": uuid.New().String(), "order_code": "RP-A005-1001", "order_name": "派修单-LY-A005-1001", "suspect_id": "", "suspect_code": "LY-A005-1001", "review_task_id": "", "area_code": "A005", "area_name": "中心区五期", "address": "中心区五期1号楼", "status": "待派修", "handler": "", "handler_phone": "", "priority": 5, "remark": "待最高优先级处理", "created_at": dayAgo},
			{"id": uuid.New().String(), "order_code": "RP-A004-1001", "order_name": "派修单-LY-A004-1001", "suspect_id": "", "suspect_code": "LY-A004-1001", "review_task_id": "", "area_code": "A004", "area_name": "北区四期", "address": "北区四期3号楼", "status": "已接单", "handler": "维修工丁", "handler_phone": "13900139004", "priority": 2, "remark": "已接单待上门", "assigned_time": dayAgo, "created_at": weekAgo},
			{"id": uuid.New().String(), "order_code": "RP-A001-1003", "order_name": "派修单-LY-A001-1003", "suspect_id": "", "suspect_code": "LY-A001-1003", "review_task_id": "", "area_code": "A001", "area_name": "东区一期", "address": "东区一期5号楼", "status": "已关闭", "handler": "维修工甲", "handler_phone": "13900139001", "priority": 1, "remark": "维修后已关闭", "assigned_time": weekAgo, "completed_at": dayAgo, "closed_at": now, "created_at": weekAgo},
		},
		WaterUsageCurves: []map[string]any{
			{"id": uuid.New().String(), "curve_code": "WC-A001-001", "curve_name": "东区一期3号楼用水曲线", "meter_code": "M-A001-003", "meter_name": "东区一期3号楼水表", "area_code": "A001", "area_name": "东区一期", "risk_level": "高", "avg_consumption": 25.5, "max_consumption": 45.2, "min_consumption": 8.3, "peak_hour": 19, "data_points": 168, "curve_type": "异常波动型", "conclusion": "", "created_at": dayAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A002-001", "curve_name": "西区二期2号楼用水曲线", "meter_code": "M-A002-002", "meter_name": "西区二期2号楼水表", "area_code": "A002", "area_name": "西区二期", "risk_level": "严重", "avg_consumption": 42.8, "max_consumption": 78.5, "min_consumption": 15.2, "peak_hour": 20, "data_points": 168, "curve_type": "持续高耗型", "conclusion": "", "created_at": dayAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A003-001", "curve_name": "南区三期2号楼用水曲线", "meter_code": "M-A003-002", "meter_name": "南区三期2号楼水表", "area_code": "A003", "area_name": "南区三期", "risk_level": "中", "avg_consumption": 18.2, "max_consumption": 35.5, "min_consumption": 5.8, "peak_hour": 18, "data_points": 168, "curve_type": "间歇异常型", "conclusion": "", "created_at": weekAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A001-002", "curve_name": "东区一期1号楼用水曲线", "meter_code": "M-A001-001", "meter_name": "东区一期1号楼水表", "area_code": "A001", "area_name": "东区一期", "risk_level": "低", "avg_consumption": 12.3, "max_consumption": 22.5, "min_consumption": 3.2, "peak_hour": 19, "data_points": 168, "curve_type": "正常居民型", "conclusion": "正常", "conclusion_time": weekAgo, "created_at": monthAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A005-001", "curve_name": "中心区五期1号楼用水曲线", "meter_code": "M-A005-001", "meter_name": "中心区五期1号楼水表", "area_code": "A005", "area_name": "中心区五期", "risk_level": "严重", "avg_consumption": 55.6, "max_consumption": 98.2, "min_consumption": 22.5, "peak_hour": 21, "data_points": 168, "curve_type": "持续高耗型", "conclusion": "", "created_at": dayAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A004-001", "curve_name": "北区四期1号楼用水曲线", "meter_code": "M-A004-001", "meter_name": "北区四期1号楼水表", "area_code": "A004", "area_name": "北区四期", "risk_level": "低", "avg_consumption": 11.8, "max_consumption": 20.3, "min_consumption": 2.8, "peak_hour": 19, "data_points": 168, "curve_type": "正常居民型", "conclusion": "正常", "conclusion_time": weekAgo, "created_at": monthAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A002-002", "curve_name": "西区二期1号楼用水曲线", "meter_code": "M-A002-001", "meter_name": "西区二期1号楼水表", "area_code": "A002", "area_name": "西区二期", "risk_level": "低", "avg_consumption": 14.5, "max_consumption": 25.8, "min_consumption": 4.5, "peak_hour": 20, "data_points": 168, "curve_type": "正常居民型", "conclusion": "正常", "conclusion_time": monthAgo, "created_at": monthAgo},
			{"id": uuid.New().String(), "curve_code": "WC-A003-002", "curve_name": "南区三期1号楼用水曲线", "meter_code": "M-A003-001", "meter_name": "南区三期1号楼水表", "area_code": "A003", "area_name": "南区三期", "risk_level": "低", "avg_consumption": 10.5, "max_consumption": 18.2, "min_consumption": 2.5, "peak_hour": 18, "data_points": 168, "curve_type": "正常居民型", "conclusion": "正常", "conclusion_time": monthAgo, "created_at": monthAgo},
		},
		CloseConclusions: []map[string]any{
			{"id": uuid.New().String(), "batch_code": "CL-10001", "batch_name": "东区一期5号楼漏损关闭", "suspect_id": "", "suspect_code": "LY-A001-1002", "review_task_id": "", "order_id": "", "area_code": "A001", "area_name": "东区一期", "status": "已关闭", "conclusion": "漏损已修复", "reason": "更换阀门后恢复", "recovery_rate": 95.0, "is_second_review": 0, "approved_by": "管理员", "approved_at": dayAgo, "created_at": weekAgo},
			{"id": uuid.New().String(), "batch_code": "CL-10002", "batch_name": "南区三期2号楼漏损关闭", "suspect_id": "", "suspect_code": "LY-A003-1001", "review_task_id": "", "order_id": "", "area_code": "A003", "area_name": "南区三期", "status": "已确认", "conclusion": "维修完成待回落", "reason": "管道修复中", "recovery_rate": 60.0, "is_second_review": 0, "approved_by": "管理员", "approved_at": dayAgo, "created_at": weekAgo},
			{"id": uuid.New().String(), "batch_code": "CL-10003", "batch_name": "北区四期3号楼漏损关闭", "suspect_id": "", "suspect_code": "LY-A004-1001", "review_task_id": "", "order_id": "", "area_code": "A004", "area_name": "北区四期", "status": "待处理", "conclusion": "需二次复核", "reason": "维修后读数未明显回落", "recovery_rate": 35.0, "is_second_review": 1, "second_review_remark": "需安排二次现场复核", "created_at": dayAgo},
			{"id": uuid.New().String(), "batch_code": "CL-10004", "batch_name": "东区一期1号楼正常关闭", "suspect_id": "", "suspect_code": "LY-A001-001", "review_task_id": "", "order_id": "", "area_code": "A001", "area_name": "东区一期", "status": "已关闭", "conclusion": "误报-正常用水", "reason": "复核确认无异常", "recovery_rate": 100.0, "is_second_review": 0, "approved_by": "管理员", "approved_at": monthAgo, "created_at": monthAgo},
		},
		RuleConfigs: []map[string]any{
			{"id": uuid.New().String(), "rule_code": "R001", "rule_name": "漏损疑点识别规则", "enabled": 1, "params": `{"increase_rate_threshold": 30, "night_min_flow_threshold": 2.0, "adjacent_diff_threshold": 20}`, "updated_at": now},
			{"id": uuid.New().String(), "rule_code": "R002", "rule_name": "复核任务超时规则", "enabled": 1, "params": `{"overdue_hours": 24, "warning_hours": 12, "escalation_levels": [1, 2, 3]}`, "updated_at": now},
			{"id": uuid.New().String(), "rule_code": "R003", "rule_name": "维修后回落判断规则", "enabled": 1, "params": `{"recovery_threshold": 80, "second_review_threshold": 60, "check_hours_after_repair": 72}`, "updated_at": now},
			{"id": uuid.New().String(), "rule_code": "R004", "rule_name": "片区优先级排序规则", "enabled": 1, "params": `{"affected_users_weight": 10, "suspect_level_weight": 20, "repair_count_weight": 5}`, "updated_at": now},
			{"id": uuid.New().String(), "rule_code": "R005", "rule_name": "调度容量预警规则", "enabled": 1, "params": `{"max_active_tasks": 10, "warning_threshold": 8, "capacity_limit": 50}`, "updated_at": now},
			{"id": uuid.New().String(), "rule_code": "R006", "rule_name": "用水曲线风险评估规则", "enabled": 1, "params": `{"high_risk_threshold": 30, "critical_threshold": 50, "normal_avg_max": 15}`, "updated_at": now},
		},
	}
}

func toNullString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func toNullTime(v any) any {
	if v == nil {
		return nil
	}
	if t, ok := v.(time.Time); ok {
		return t
	}
	if pt, ok := v.(*time.Time); ok {
		if pt == nil {
			return nil
		}
		return *pt
	}
	return nil
}

func SeedDatabase() error {
	data := GetSeedData()
	db := database.GetDB()
	now := time.Now()

	tables := []string{
		"meter_readings", "area_pipelines", "leakage_suspects",
		"review_tasks", "repair_orders", "water_usage_curves",
		"close_conclusions", "rule_configs",
	}
	for _, table := range tables {
		db.Exec("DELETE FROM " + table)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, m := range data.MeterReadings {
		_, err := tx.Exec(`INSERT INTO meter_readings (id, meter_code, meter_name, area_code, area_name,
			reading, prev_reading, consumption, status, is_suspicious, suspicious_reason,
			reading_time, updated_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m["id"], m["meter_code"], m["meter_name"], m["area_code"], m["area_name"],
			m["reading"], m["prev_reading"], m["consumption"], m["status"], m["is_suspicious"],
			toNullString(m["suspicious_reason"]), m["reading_time"], now, now)
		if err != nil {
			return err
		}
	}

	for _, p := range data.AreaPipelines {
		_, err := tx.Exec(`INSERT INTO area_pipelines (id, pipeline_code, pipeline_name, area_code, area_name,
			status, length, material, installed_date, updated_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p["id"], p["pipeline_code"], p["pipeline_name"], p["area_code"], p["area_name"],
			p["status"], p["length"], p["material"], p["installed_date"], now, now)
		if err != nil {
			return err
		}
	}

	for _, s := range data.LeakageSuspects {
		_, err := tx.Exec(`INSERT INTO leakage_suspects (id, suspect_code, suspect_name, meter_code, meter_name,
			area_code, area_name, level, status, handler, handler_phone, increase_rate,
			night_min_flow, adjacent_diff, suspicious_score, assigned_time, completed_time,
			created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s["id"], s["suspect_code"], s["suspect_name"], s["meter_code"], s["meter_name"],
			s["area_code"], s["area_name"], s["level"], s["status"],
			toNullString(s["handler"]), toNullString(s["handler_phone"]),
			s["increase_rate"], s["night_min_flow"], s["adjacent_diff"], s["suspicious_score"],
			toNullTime(s["assigned_time"]), toNullTime(s["completed_time"]),
			s["created_at"], now)
		if err != nil {
			return err
		}
	}

	for _, t := range data.ReviewTasks {
		_, err := tx.Exec(`INSERT INTO review_tasks (id, task_code, task_name, suspect_id, suspect_code,
			area_code, area_name, handler, window_start, window_end, status, priority,
			overdue_level, remark, review_result, completed_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t["id"], t["task_code"], t["task_name"], t["suspect_id"], t["suspect_code"],
			t["area_code"], t["area_name"], t["handler"], t["window_start"], t["window_end"],
			t["status"], t["priority"], t["overdue_level"], toNullString(t["remark"]),
			toNullString(t["review_result"]), toNullTime(t["completed_at"]),
			t["created_at"], now)
		if err != nil {
			return err
		}
	}

	for _, o := range data.RepairOrders {
		_, err := tx.Exec(`INSERT INTO repair_orders (id, order_code, order_name, suspect_id, suspect_code,
			review_task_id, area_code, area_name, address, status, handler, handler_phone,
			priority, remark, assigned_time, completed_at, closed_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			o["id"], o["order_code"], o["order_name"], o["suspect_id"], o["suspect_code"],
			o["review_task_id"], o["area_code"], o["area_name"], o["address"], o["status"],
			toNullString(o["handler"]), toNullString(o["handler_phone"]),
			o["priority"], toNullString(o["remark"]),
			toNullTime(o["assigned_time"]), toNullTime(o["completed_time"]),
			toNullTime(o["closed_at"]), o["created_at"], now)
		if err != nil {
			return err
		}
	}

	for _, c := range data.WaterUsageCurves {
		_, err := tx.Exec(`INSERT INTO water_usage_curves (id, curve_code, curve_name, meter_code, meter_name,
			area_code, area_name, risk_level, avg_consumption, max_consumption, min_consumption,
			peak_hour, data_points, curve_type, conclusion, conclusion_time, updated_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c["id"], c["curve_code"], c["curve_name"], c["meter_code"], c["meter_name"],
			c["area_code"], c["area_name"], c["risk_level"], c["avg_consumption"], c["max_consumption"],
			c["min_consumption"], c["peak_hour"], c["data_points"], c["curve_type"],
			toNullString(c["conclusion"]), toNullTime(c["conclusion_time"]),
			now, c["created_at"])
		if err != nil {
			return err
		}
	}

	for _, cl := range data.CloseConclusions {
		_, err := tx.Exec(`INSERT INTO close_conclusions (id, batch_code, batch_name, suspect_id, suspect_code,
			review_task_id, order_id, area_code, area_name, status, conclusion, reason,
			recovery_rate, is_second_review, second_review_remark, approved_by, approved_at,
			created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			cl["id"], cl["batch_code"], cl["batch_name"], cl["suspect_id"], cl["suspect_code"],
			cl["review_task_id"], toNullString(cl["order_id"]), cl["area_code"], cl["area_name"],
			cl["status"], cl["conclusion"], toNullString(cl["reason"]), cl["recovery_rate"],
			cl["is_second_review"], toNullString(cl["second_review_remark"]),
			toNullString(cl["approved_by"]), toNullTime(cl["approved_at"]),
			cl["created_at"], now)
		if err != nil {
			return err
		}
	}

	for _, r := range data.RuleConfigs {
		_, err := tx.Exec(`INSERT INTO rule_configs (id, rule_code, rule_name, enabled, params, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			r["id"], r["rule_code"], r["rule_name"], r["enabled"], r["params"], r["updated_at"])
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("成功初始化 %d 条水表读数记录", len(data.MeterReadings))
	log.Printf("成功初始化 %d 条片区管线记录", len(data.AreaPipelines))
	log.Printf("成功初始化 %d 条漏损疑点记录", len(data.LeakageSuspects))
	log.Printf("成功初始化 %d 条复核任务记录", len(data.ReviewTasks))
	log.Printf("成功初始化 %d 条派修单记录", len(data.RepairOrders))
	log.Printf("成功初始化 %d 条用水曲线记录", len(data.WaterUsageCurves))
	log.Printf("成功初始化 %d 条关闭结论记录", len(data.CloseConclusions))
	log.Printf("成功初始化 %d 条规则配置记录", len(data.RuleConfigs))

	return nil
}

func ResetDatabase() error {
	db := database.GetDB()

	tables := []string{
		"audit_logs",
		"close_conclusions",
		"water_usage_curves",
		"repair_orders",
		"review_tasks",
		"leakage_suspects",
		"area_pipelines",
		"meter_readings",
		"rule_configs",
	}

	for _, table := range tables {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			return err
		}
	}

	log.Println("数据库已重置")
	return SeedDatabase()
}
