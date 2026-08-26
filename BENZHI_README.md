基于 Go 实现的 WebPress 高速卷筒印刷联控项目，一款面向纸带、套准、干燥与不停机换卷的 HTTP 控制服务。

服务默认监听 `127.0.0.1:21245`，使用本地 JSONL 事件日志和原子快照保存运行状态。

启动命令：`go run ./cmd/webpress`

构建命令：`go build -mod=vendor ./...`
