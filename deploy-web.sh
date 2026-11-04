#!/usr/bin/env bash
# 前端部署脚本 (在服务器上、项目根目录执行)
# 用法: ./deploy-web.sh
#   - 拉取最新代码 (可选, 见 PULL 开头说明)
#   - 安装依赖 + 构建
#   - 同步产物到 Nginx 目录 (--delete 清掉旧的 hash 产物)

set -euo pipefail

# ---------- 配置区 ----------
PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"   # 脚本所在目录 = 项目根目录
DIST_DIR="$PROJECT_DIR/web/dist"
NGINX_DIR="/var/www/maja/dist"
PULL_FIRST="${PULL_FIRST:-1}"   # 设 PULL_FIRST=0 ./deploy-web.sh 可跳过 git pull
# ----------------------------

cd "$PROJECT_DIR"

# 1. 拉代码 (服务器本地有改动时会失败, 按需先处理)
if [[ "$PULL_FIRST" == "1" ]]; then
    echo "==> git pull"
    git pull --ff-only
fi

# 2. 安装依赖 + 构建
echo "==> npm ci"
cd web
npm ci --no-audit --no-fund

echo "==> npm run build"
npm run build

# 3. 检查产物
if [[ ! -f "$DIST_DIR/index.html" ]]; then
    echo "!! 构建产物缺失: $DIST_DIR/index.html 不存在" >&2
    exit 1
fi

# 4. 同步到 Nginx 目录 (--delete 删除已被替换的旧 hash 文件)
echo "==> 同步到 $NGINX_DIR"
sudo mkdir -p "$NGINX_DIR"
sudo rsync -av --delete "$DIST_DIR/" "$NGINX_DIR/"

# 5. 校验 Nginx 配置 (静态文件更新其实不需要 reload, 这里只是顺手体检)
echo "==> nginx config check"
sudo nginx -t

echo ""
echo "✅ 前端部署完成 → http://服务器IP/"
echo "   (如需检查线上效果: curl -I http://localhost/)"
