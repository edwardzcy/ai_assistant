#!/bin/bash

# SSE Service 启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置文件路径
CONFIG_FILE="${CONFIG_FILE:-./configs/config.yaml}"

# 日志目录
LOG_DIR="${LOG_DIR:-./logs}"

# 检查配置文件
if [ ! -f "$CONFIG_FILE" ]; then
    echo -e "${RED}错误: 配置文件不存在: $CONFIG_FILE${NC}"
    exit 1
fi

# 创建日志目录
mkdir -p "$LOG_DIR"

# 检查可执行文件
if [ ! -f "./sse-service" ]; then
    echo -e "${YELLOW}可执行文件不存在，开始编译...${NC}"
    go build -o sse-service ./cmd/server
    if [ $? -ne 0 ]; then
        echo -e "${RED}编译失败${NC}"
        exit 1
    fi
    echo -e "${GREEN}编译成功${NC}"
fi

# 启动服务
echo -e "${GREEN}启动 SSE Service...${NC}"
echo -e "${YELLOW}配置文件: $CONFIG_FILE${NC}"
echo -e "${YELLOW}日志目录: $LOG_DIR${NC}"
echo ""

./sse-service -config "$CONFIG_FILE"
