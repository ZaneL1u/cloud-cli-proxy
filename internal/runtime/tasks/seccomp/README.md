# Codex 嵌套沙箱

仅用于需要运行 Codex 工作区沙箱、且已评估容器隔离风险的受管主机。默认为空，维持 Docker 原策略。适用于使用 Docker 本地引擎的 amd64 和 arm64 部署。

1. 在控制面或独立执行端的环境变量 `CODEX_SANDBOX_HOST_IDS` 中填入完整主机 ID，多个 ID 用英文逗号分隔。Docker Compose 部署可使用项目的 `.env`。不接受通配符或 ID 前缀。
2. 更新实际执行 Docker 命令的服务以加载配置。策略在创建容器时生效，对已有容器的普通停止和启动无效。不要直接重建在用主机。先核对数据挂载、容器可写层、凭据和出口，做好备份，并安排停机。旧容器和替代容器不得同时写入同一份数据。
3. 在空白测试项目中以普通用户运行 `codex sandbox -c sandbox_mode=workspace-write -- /bin/pwd`，再检查项目内读写、项目外写入拒绝、只读模式和网络隔离。确认真实会话可用后再清理原容器。

## 边界

策略作用于容器内所有进程。它允许 Bubblewrap 使用的特定 clone 命名空间组合和仅创建用户命名空间的 unshare，并放行 mount、umount2、pivot_root。后面三项仍受内核的权限检查约束，但增加了内核攻击面。未启用特权模式、SYS_ADMIN，也未关闭 seccomp。Docker 的自定义策略替代引擎默认策略，升级引擎或 Codex 时需重新对比上游和验证。若平台另有更严格的系统调用策略，请勿直接覆盖该策略。

## 来源与修改

`profile.json` 基于 [Moby profiles 的 seccomp/v0.2.3 默认配置](https://github.com/moby/profiles/blob/seccomp/v0.2.3/seccomp/default.json)，按 Apache License 2.0 分发，见同目录 LICENSE。保留原规则并在 syscalls 数组末尾追加了上述三条允许规则，重新格式化了 JSON。验证版本为 Docker Engine 29.6.1、29.8.2 和 Codex 0.180.0。
