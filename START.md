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
