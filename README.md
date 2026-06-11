# 漏损分级计算 API

水务抄表漏损分级与复核派修运营的领域规则 API，基于 Go + Fiber + SQLite 构建。

## 项目概述

本项目面向"水务抄表漏损分级与复核派修运营"场景，提供漏损疑点识别、复核任务调度、派修单管理、用水曲线分析等核心功能。

### 目标用户

- 抄表员
- 漏损分析员
- 维修调度

### 技术栈

- Go 1.21+
- Fiber v2.52.0 (Web框架)
- SQLite (数据库)
- go-sqlite3 (SQLite驱动)

## 核心功能模块

### 1. 水表读数管理 (Meter Readings)
- 列表查询
- 创建读数
- 更新读数
- 状态流转

### 2. 片区管线管理 (Area Pipelines)
- 列表查询
- 批量导入
- 复核处理
- 状态管理

### 3. 漏损疑点管理 (Leakage Suspects)
- 查询筛选
- 疑点识别
- 状态流转

### 4. 复核任务管理 (Review Tasks)
- 异常聚合
- 状态流转
- 超时检测

### 5. 派修单管理 (Repair Orders)
- 列表查询
- 创建派修
- 状态流转
- 历史记录

### 6. 用水曲线分析 (Water Usage Curves)
- 曲线查询
- 结论处理
- 高风险预警

### 7. 关闭结论管理 (Close Conclusions)
- 结论列表
- 处理确认
- 二次复核

### 8. 规则配置 (Rule Configs)
- 规则列表
- 启用/停用
- 参数配置

### 9. 领域计算 (Domain Calculations)
- 漏损发现率计算
- 复核完成率计算
- 维修后回落率计算
- 片区优先级排序
- 调度容量评估
- 冲突检测

### 10. 统计汇总 (Statistics)
- 总体统计
- 分项指标

### 11. 数据导出 (Export)
- CSV/JSON导出

### 12. 审计日志 (Audit Logs)
- 操作记录查询

## 领域规则

### 规则1: 漏损疑点识别
根据读数突增比例、夜间最小流量和相邻表差异计算疑点评分：
- 读数突增 > 50% 或消耗 > 100吨：标记为预警
- 综合评分 >= 80：严重等级
- 综合评分 >= 60：高等级
- 综合评分 >= 30：中等级
- 综合评分 < 30：低等级

### 规则2: 复核任务超时处理
- 超过时限未完成自动提升疑点等级
- 超时级别达到2级时触发提醒调度

### 规则3: 维修后回落评估
- 维修完成后72小时检查用水曲线
- 回落率 < 80% 自动生成二次复核任务

### 规则4: 片区漏损优先级排序
按以下权重计算优先级：
- 疑点等级权重: 20
- 影响户数权重: 10
- 历史维修次数权重: 5

## API 端点列表

### 水表读数
- `GET /api/v1/meter-readings/` - 列表查询
- `POST /api/v1/meter-readings/` - 创建读数
- `GET /api/v1/meter-readings/:id` - 获取详情
- `PUT /api/v1/meter-readings/:id` - 更新读数
- `PUT /api/v1/meter-readings/:id/status` - 更新状态

### 漏损疑点
- `GET /api/v1/leakage-suspects/` - 列表查询
- `GET /api/v1/leakage-suspects/:id` - 获取详情
- `PUT /api/v1/leakage-suspects/:id/status` - 更新状态
- `POST /api/v1/leakage-suspects/create-from-meter` - 从水表创建疑点

### 片区管线
- `GET /api/v1/area-pipelines/` - 列表查询
- `POST /api/v1/area-pipelines/batch-import` - 批量导入
- `PUT /api/v1/area-pipelines/:id/review` - 复核处理
- `PUT /api/v1/area-pipelines/:id/status` - 更新状态

### 复核任务
- `GET /api/v1/review-tasks/` - 列表查询
- `POST /api/v1/review-tasks/` - 创建任务
- `PUT /api/v1/review-tasks/:id/status` - 更新状态
- `GET /api/v1/review-tasks/aggregate` - 异常聚合
- `POST /api/v1/review-tasks/check-overdue` - 超时检测

### 派修单
- `GET /api/v1/repair-orders/` - 列表查询
- `POST /api/v1/repair-orders/` - 创建派修单
- `PUT /api/v1/repair-orders/:id/status` - 更新状态
- `GET /api/v1/repair-orders/history` - 历史记录

### 用水曲线
- `GET /api/v1/water-curves/` - 列表查询
- `PUT /api/v1/water-curves/:id/conclusion` - 处理结论
- `GET /api/v1/water-curves/high-risk` - 高风险曲线

### 关闭结论
- `GET /api/v1/close-conclusions/` - 列表查询
- `POST /api/v1/close-conclusions/` - 创建结论
- `PUT /api/v1/close-conclusions/:id/process` - 处理结论
- `GET /api/v1/close-conclusions/by-suspect` - 按疑点查询

### 规则配置
- `GET /api/v1/rules/` - 规则列表
- `PUT /api/v1/rules/:id/enabled` - 启用/停用
- `PUT /api/v1/rules/:id/params` - 更新参数

### 领域计算
- `POST /api/v1/calculate/` - 领域计算
- `GET /api/v1/calculate/area-priority` - 片区优先级
- `GET /api/v1/calculate/conflicts` - 冲突检测
- `GET /api/v1/calculate/warnings` - 预警信息

### 统计
- `GET /api/v1/statistics/overall` - 总体统计

### 导出
- `GET /api/v1/export/` - 数据导出

### 审计
- `GET /api/v1/audit/` - 审计日志
- `GET /api/v1/audit/entity` - 按实体查询

### 种子数据
- `POST /api/v1/seed/reset` - 重置种子数据

### 健康检查
- `GET /health` - 服务健康检查

## 安装依赖

```bash
cd leakage-api
go mod tidy
```

## 初始化数据库

首次运行会自动创建 SQLite 数据库文件 `leakage.db` 并执行迁移。

## 启动服务

```bash
go run src/main.go
```

服务将在端口 8080 启动。

## 重置种子数据

```bash
curl -X POST http://localhost:8080/api/v1/seed/reset
```

或通过 API 调用重置所有种子数据。

## 运行测试

### 单元测试

```bash
go test ./tests/unit/... -v
```

### 集成测试

```bash
go test ./tests/integration/... -v
```

## API 使用示例

### 创建水表读数

```bash
curl -X POST http://localhost:8080/api/v1/meter-readings/ \
  -H "Content-Type: application/json" \
  -d '{
    "meter_code": "M-A001-001",
    "meter_name": "东区一期1号楼水表",
    "area_code": "A001",
    "area_name": "东区一期",
    "reading": 1250.5
  }'
```

### 查询漏损疑点

```bash
curl "http://localhost:8080/api/v1/leakage-suspects/?area_code=A001&level=高"
```

### 计算漏损发现率

```bash
curl -X POST http://localhost:8080/api/v1/calculate/ \
  -H "Content-Type: application/json" \
  -d '{
    "type": "detection_rate",
    "area_code": "A001",
    "start_date": "2024-01-01",
    "end_date": "2024-12-31"
  }'
```

### 获取片区优先级

```bash
curl http://localhost:8080/api/v1/calculate/area-priority
```

### 获取预警信息

```bash
curl http://localhost:8080/api/v1/calculate/warnings
```

### 导出数据

```bash
curl "http://localhost:8080/api/v1/export/?type=suspects&format=json"
```

### 获取统计信息

```bash
curl "http://localhost:8080/api/v1/statistics/overall"
```

## 配置

可通过环境变量配置：

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| DB_PATH | ./leakage.db | 数据库文件路径 |
| SERVER_PORT | 8080 | 服务监听端口 |
| ENVIRONMENT | development | 运行环境 |

## 数据库重置

### 方法1: API重置

```bash
curl -X POST http://localhost:8080/api/v1/seed/reset
```

### 方法2: 删除数据库文件

```bash
rm leakage.db
go run src/main.go
```
