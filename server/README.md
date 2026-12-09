# Go 后端

网页游戏的服务端骨架，只依赖 Go 标准库。

## 启动

```bash
go run ./cmd/server
# 或指定端口
PORT=9000 go run ./cmd/server
```

## API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/game/state` | 当前对局状态 |
| POST | `/api/game/click` | 分数 +1 |
| POST | `/api/game/reset` | 重置对局 |
| GET | `/api/scores?limit=10` | 排行榜 |
| POST | `/api/scores` | 提交成绩 `{"name":"玩家","score":10}` |

数据暂存在内存，进程重启后清空。要持久化时替换 `internal/game/store.go` 的实现即可。

构建前端后（`cd ../web && npm run build`），本服务会同时托管 `../web/dist` 下的静态页面，访问 `http://localhost:8080` 即可打开游戏。
