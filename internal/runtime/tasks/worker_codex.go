package tasks

import (
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"
)

//go:embed seccomp/profile.json
var codexProfile []byte

var errCodexProfile = errors.New("无法准备 Codex 的 seccomp 策略")

func usesCodexProfile(hostID string) bool {
	if hostID == "" {
		return false
	}
	for id := range strings.SplitSeq(os.Getenv("CODEX_SANDBOX_HOST_IDS"), ",") {
		if strings.TrimSpace(id) == hostID {
			return true
		}
	}
	return false
}

// Docker CLI 在 create 时读取策略，之后由引擎持久化。重建前须先确认文件可用。
// Worker 在并发任务间共享，临时路径只能保存在本次操作的副本上。
func (w *Worker) withHostProfile(hostID string, run func(*Worker) error) error {
	if !usesCodexProfile(hostID) {
		return run(w)
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return fmt.Errorf("%w: 不支持当前架构", errCodexProfile)
	}
	f, err := os.CreateTemp("", "cloud-cli-seccomp-*.json")
	if err != nil {
		return fmt.Errorf("%w: %w", errCodexProfile, err)
	}
	defer func() {
		if err := os.Remove(f.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Warn("清理 Codex 临时策略失败", "error", err)
		}
	}()
	_, writeErr := f.Write(codexProfile)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return fmt.Errorf("%w: %w", errCodexProfile, err)
	}
	scoped := *w
	scoped.seccompPath = f.Name()
	return run(&scoped)
}
