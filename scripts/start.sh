#!/bin/bash

echo "=== 漏损分级计算 API 启动脚本 ==="

echo "1. 下载依赖..."
go mod tidy

echo "2. 初始化数据库..."
if [ ! -f "./leakage.db" ]; then
    echo "数据库文件不存在，将自动创建..."
fi

echo "3. 启动服务..."
go run src/main.go
