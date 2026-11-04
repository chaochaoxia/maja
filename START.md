# 启动前后端

需要本机已安装 Go、Node.js 和 MySQL。后端会在启动时读取项目根目录的 `.env`。如果库还不存在，会自动创建数据库和表。

## 配置

在项目根目录执行：

```bash
cp .env.example .env
```

Windows 没有 `cp` 时，把 `.env.example` 复制一份并改名为 `.env`。

然后编辑 `.env`：

| 变量 | 作用 |
| --- | --- |
| `PORT` | 后端监听地址，默认 `:8080`。前端开发服务器把接口和 WebSocket 代理到这个端口。 |
| `MAJA_MYSQL_DSN` | MySQL 连接串。 |

已经在系统环境里设置的同名变量会覆盖 `.env`。

## Mac

在项目根目录执行：

```bash
chmod +x start.sh
./start.sh
```

脚本会先启动后端，再启动前端。浏览器打开 http://127.0.0.1:5173/ 。在这个终端按 `Ctrl+C` 会同时停掉前端和后端。

## Windows

在项目根目录双击 `start.bat`，或在命令提示符里执行：

```bat
start.bat
```

后端会在标题为 `maja-server` 的新窗口里运行，前端留在当前窗口。关掉前端窗口后，还需要关掉 `maja-server` 窗口，后端才会停止。

浏览器同样打开 http://127.0.0.1:5173/ 。

## 分开启动

后端在项目根目录：

```bash
go run ./cmd/server
```

前端在 `web` 目录：

```bash
npm install
npm run dev -- --host 127.0.0.1 --port 5173
```

Windows 的命令相同，进入目录用 `cd web`。

## 用 Docker 部署后端

服务器需要安装 Docker 和 Docker Compose。MySQL 用服务器上已有的实例，不放进这个镜像。

在服务器上进入项目根目录，准备 `.env`。容器里的 `127.0.0.1` 指的是容器自己，不是宿主机。MySQL 如果装在同一台服务器上，连接串写成：

```text
MAJA_MYSQL_DSN=root:数据库密码@tcp(host.docker.internal:3306)/maja?charset=utf8mb4&parseTime=True&loc=Local
```

`PORT` 保持 `:8080`。启动：

```bash
docker compose up -d --build
```

看到容器状态为 running 后，本机执行 `curl http://127.0.0.1:8080/health`，返回 `ok` 即后端已就绪。更新代码后重新执行同一条命令。停止用 `docker compose down`。

前端仍是静态页面。在 `web` 目录执行 `npm install` 和 `npm run build`，把生成的 `web/dist` 交给 Nginx。需要把 `/api` 反代到 `http://127.0.0.1:8080`，并把 `/ws` 反代到同一地址，且打开 WebSocket 升级：

```nginx
location /api/ {
    proxy_pass http://127.0.0.1:8080;
}

location /ws/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header Host $host;
}
```
