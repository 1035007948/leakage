#!/bin/bash

echo "=== 重置漏损分级计算 API 数据库 ==="

echo "1. 删除旧数据库..."
rm -f ./leakage.db

echo "2. 重新运行应用以创建数据库..."
go run src/main.go &
APP_PID=$!

sleep 3

echo "3. 重置种子数据..."
curl -X POST http://localhost:8080/api/v1/seed/reset

echo "4. 关闭应用..."
kill $APP_PID 2>/dev/null

echo "=== 数据库重置完成 ==="
