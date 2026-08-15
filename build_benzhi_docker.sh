#!/bin/bash
# build_benzhi_docker.sh - File Renamer 项目 Docker 镜像构建脚本
# 用法: ./build_benzhi_docker.sh [镜像名] [标签] [平台]
# 默认: 镜像名=file-renamer, 标签=latest, 平台=linux/amd64

set -e

# ============================================================
# 1. 基础配置
# ============================================================
IMAGE_NAME="${1:-file-renamer}"
IMAGE_TAG="${2:-latest}"
PLATFORM="${3:-linux/amd64}"
CONTEXT_PATH="${4:-.}"

# ============================================================
# 2. 前置检查
# ============================================================
echo "============================================"
echo " File Renamer Docker 镜像构建脚本"
echo "============================================"
echo ""

# 检查 Docker 是否可用
if ! docker info > /dev/null 2>&1; then
    echo "❌ 错误: Docker 服务未启动，请先启动 Docker"
    echo "   可通过 'sudo systemctl start docker' 启动"
    exit 1
fi

# 检查 Dockerfile 是否存在
if [ ! -f "${CONTEXT_PATH}/benzhi.Dockerfile" ]; then
    echo "❌ 错误: 找不到 benzhi.Dockerfile"
    echo "   请确保 Dockerfile 在 ${CONTEXT_PATH} 目录下"
    exit 1
fi

# 检查 go.mod 是否存在
if [ ! -f "${CONTEXT_PATH}/go.mod" ]; then
    echo "❌ 错误: 找不到 go.mod 文件"
    exit 1
fi

echo "✅ Docker 服务已就绪"
echo "✅ Dockerfile 已找到"
echo "✅ 项目文件完整"
echo ""

# ============================================================
# 3. 构建信息
# ============================================================
echo "📋 构建信息:"
echo "   镜像名称: ${IMAGE_NAME}"
echo "   镜像标签: ${IMAGE_TAG}"
echo "   目标平台: ${PLATFORM}"
echo "   构建上下文: $(realpath ${CONTEXT_PATH})"
echo ""

# ============================================================
# 4. 执行构建
# ============================================================
echo "🚀 开始构建镜像..."
echo ""

docker build \
    -f "${CONTEXT_PATH}/benzhi.Dockerfile" \
    -t "${IMAGE_NAME}:${IMAGE_TAG}" \
    --platform "${PLATFORM}" \
    "${CONTEXT_PATH}"

BUILD_EXIT_CODE=$?

# ============================================================
# 5. 构建结果
# ============================================================
if [ $BUILD_EXIT_CODE -eq 0 ]; then
    echo ""
    echo "✅============================================"
    echo "  镜像构建成功!"
    echo "============================================"
    echo ""
    
    echo "📦 镜像信息:"
    docker images "${IMAGE_NAME}:${IMAGE_TAG}"
    echo ""
    
    echo "▶️  运行示例:"
    echo "   # 前台运行（查看日志）:"
    echo "   docker run --rm -p 8080:8080 ${IMAGE_NAME}:${IMAGE_TAG}"
    echo ""
    echo "   # 后台运行:"
    echo "   docker run -d -p 8080:8080 --name file-renamer ${IMAGE_NAME}:${IMAGE_TAG}"
    echo ""
    echo "   # 进入容器交互式验证:"
    echo "   docker run --rm -it ${IMAGE_NAME}:${IMAGE_TAG} /bin/bash"
    echo ""
    echo "   # 测试健康检查:"
    echo "   curl http://localhost:8080/health"
    echo ""
    echo "🌐 API 端点:"
    echo "   POST   /api/tasks           创建重命名任务"
    echo "   GET    /api/tasks           列出所有任务"
    echo "   GET    /api/tasks/{id}      获取任务详情"
    echo "   DELETE /api/tasks/{id}      删除任务"
    echo "   POST   /api/tasks/{id}/execute  执行任务"
    echo "   POST   /api/rename          立即执行重命名"
    echo "   POST   /api/preview         预览重命名"
    echo "   GET    /api/logs            列出操作日志"
    echo "   GET    /health              健康检查"
    echo "   GET    /ready               就绪检查"
else
    echo ""
    echo "❌ 镜像构建失败 (退出码: ${BUILD_EXIT_CODE})"
    echo "   请检查上方错误信息"
    exit 1
fi
