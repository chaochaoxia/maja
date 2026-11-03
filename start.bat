@echo off
setlocal
cd /d "%~dp0"

if not exist .env (
  echo 缺少 .env。请先把 .env.example 复制为 .env，然后填写数据库连接。
  exit /b 1
)

if not exist web\node_modules (
  call npm install --prefix web
  if errorlevel 1 exit /b 1
)

set GO111MODULE=on
start "maja-server" cmd /c "go run ./cmd/server"

echo 后端已在新窗口启动，前端地址 http://127.0.0.1:5173/
call npm run dev --prefix web -- --host 127.0.0.1 --port 5173
