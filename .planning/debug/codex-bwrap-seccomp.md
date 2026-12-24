---
status: resolved
trigger: "Codex 在受管主机内无法执行工作区命令，Bubblewrap 创建命名空间失败"
created: 2026-12-24
updated: 2026-12-24
---

## Current Focus

hypothesis: Docker 内置 seccomp 拒绝嵌套命名空间及后续挂载操作。
next_action: 发布包含本次改动的控制面后，按需设置主机 ID。未发布前不要使用旧配置重建已修复主机。

## Symptoms

普通用户能读取项目。Codex 0.180.0 的 workspace-write 模式在项目内和临时目录执行 pwd 均在命令启动前失败，退出码 1。审批策略阻止沙箱外重试。

## Evidence

- 受管主机没有 SYS_ADMIN，Docker 29.6.1 内置 seccomp 生效，unshare --user 返回 EPERM。旧能力测试仅检查了容器启动参数，未运行 Codex。
- 同镜像、同程序、同 UID 的离线 x86_64 对照中，默认策略失败，候选策略通过。项目内可写，上级目录、.git、.codex 与只读模式的写入均失败。ARM64 对照也通过。
- 现场切换保留原容器和数据挂载。新容器的 SSH 握手、密钥摘要、出口、DNS 和隧道已核对。CLI 和应用服务端在原项目内执行 pwd 和 ls 成功，临时读写验收通过并清理。客户界面未直接验收。

## Resolution

不使用特权模式、全局禁用 seccomp 或变更 Codex 审批。外层策略只应用于明确选择的主机。已有容器需另行迁移，停止再启动不会重新解析创建参数。

## Verification

- 2026-12-24，Worker 在创建、重建和启动补建时使用 CODEX_SANDBOX_HOST_IDS 精确匹配主机。准备失败不会停止在用容器。创建失败不再把含凭据的命令行附到任务错误中。
- 主机选择、策略摘要、清理、预检失败和错误信息回归均通过。任务包 79 项通过。首次全仓测试因本地 trimpath 导致测试夹具路径无效。用 GOFLAGS=-mod=readonly 重跑默认 Go 测试及竞争检测，1131 项通过，6 项跳过（Linux 或 root 限定、缺少 SSHFS、原有套接字用例主动跳过）。未运行带 e2e 标签的完整环境测试。
- 全仓 Go 构建、go vet、任务包增量 lint、Compose 配置检查通过。现场通过受控容器切换单独应用同一策略，未部署新控制面。
