# task197-eisselect 评测说明

电池电化学阻抗等效模型选择服务（纯后端 Go 服务）。

## 构建与运行

```bash
# 构建二进制
CGO_ENABLED=0 GOTOOLCHAIN=local go build -o eisselect ./cmd/eisselect

# 端到端自检（评测入口，退出码 0 = 通过）
./eisselect --smoke-test

# 启动服务
./eisselect --addr :8080 --db ./task197-eisselect.db
```

## --smoke-test 契约

`--smoke-test` 不启动长驻服务，而是依次执行：

1. 合成带噪声的阻抗谱并上传为数据集（验证谱点校验、哈希幂等去重）；
2. 登记 R-RC 与 R-RQ 两个候选拓扑；
3. 同一数据集并行拟合两个不同拓扑（验证并发约束：同拓扑不重复运行）；
4. 对两个任务做残差诊断（识别 R-RC 的系统偏差）；
5. 屏蔽异常频段、重跑 R-RC 得到更稳健拟合；
6. 创建比较组、计算综合得分、发布版本化结论；
7. 关闭数据库并重新打开，验证持久化与重启恢复（迭代快照续传）。

全部成功以退出码 0 结束；任一环节失败以非 0 退出并打印原因。

## Docker 双架构

```bash
# 构建并运行自检（linux/amd64 或 linux/arm64）
bash build_benzhi_docker.sh task197-eisselect linux/amd64
docker run --rm task197-eisselect --smoke-test
```

Dockerfile 已设置 `ENTRYPOINT ["/app/eisselect"]` 与 `CMD ["--smoke-test"]`，
`docker run` 直接执行自检，无需追加路径参数。

## API

全部路由以 `/api` 开头，详见 README.md 的 API 表格。核心闭环：
数据集 → 拓扑 → 拟合任务 → 残差诊断 → 频段屏蔽 → 重跑 → 结论发布。
