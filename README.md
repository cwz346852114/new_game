# Web 游戏项目

- `server/` — Go 后端（标准库，HTTP API + 可选静态托管）
- `web/` — React 前端（Vite + TypeScript）

## 开发模式（推荐）

```bash
# 终端 1：后端
cd server && go run ./cmd/server

# 终端 2：前端
cd web && npm install && npm run dev
```

打开 http://localhost:5173 。Vite 已把 `/api` 代理到 `http://localhost:8080`。

## 单服务模式

```bash
cd web && npm run build
cd ../server && go run ./cmd/server
```

打开 http://localhost:8080 ，由 Go 服务直接托管前端页面。
