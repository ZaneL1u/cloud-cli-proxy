package tasks

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zanel1u/cloud-cli-proxy/internal/agentapi"
)

func TestCodexSeccompHostIsolation(t *testing.T) {
	t.Setenv("CODEX_SANDBOX_HOST_IDS", "h-11, h-2 ,h-3")
	w := &Worker{}
	for _, tc := range []struct {
		id      string
		enabled bool
	}{{"h-1", false}, {"h-2", true}, {"h-3", true}, {"other", false}} {
		t.Run(tc.id, func(t *testing.T) {
			var profile string
			err := w.withHostProfile(tc.id, func(scoped *Worker) error {
				args, err := scoped.buildCreateArgs(minimalCreateHostRequest(tc.id), "test", "test", nil)
				if err != nil {
					t.Fatal(err)
				}
				if slices.Contains(args, "SYS_ADMIN") || slices.Contains(args, "--privileged") || !slices.Contains(args, "NET_RAW") {
					t.Fatal("容器能力变化")
				}
				for i, arg := range args {
					if !strings.HasPrefix(arg, "seccomp=") {
						continue
					}
					if i == 0 || args[i-1] != "--security-opt" || profile != "" {
						t.Fatal("seccomp 参数位置或数量错误")
					}
					profile = strings.TrimPrefix(arg, "seccomp=")
					data, err := os.ReadFile(profile)
					if err != nil {
						t.Fatal(err)
					}
					if fmt.Sprintf("%x", sha256.Sum256(data)) != "6fcd353b743a2fa24da064e2c350b1f722f7e5e599b3ab26843fc9d975b3b525" {
						t.Fatal("策略与已验收版本不一致")
					}
				}
				return context.Canceled
			})
			if err != context.Canceled || (profile != "") != tc.enabled {
				t.Fatalf("主机选择错误，err=%v", err)
			}
			if profile != "" {
				if _, err := os.Stat(profile); !os.IsNotExist(err) {
					t.Fatal("未清理临时策略")
				}
			}
		})
	}
}

func TestCodexProfileFailureDoesNotStopHost(t *testing.T) {
	t.Setenv("CODEX_SANDBOX_HOST_IDS", "target")
	missing := t.TempDir() + "/missing"
	for _, key := range []string{"TMPDIR", "TEMP", "TMP"} {
		t.Setenv(key, missing)
	}
	saved := dockerRunner
	t.Cleanup(func() { dockerRunner = saved })
	dockerRunner = func(context.Context, ...string) ([]byte, error) {
		t.Fatal("策略准备失败时不应调用 Docker")
		return nil, nil
	}
	req := minimalCreateHostRequest("target")
	req.Action = agentapi.ActionRebuildHost
	result := (&Worker{}).Execute(context.Background(), req)
	if result.Status != taskStateFailed || !strings.Contains(result.ErrorMessage, "seccomp") {
		t.Fatalf("错误状态 %v", result)
	}
}

func TestDockerCreateProfileErrorDoesNotExposeCredentials(t *testing.T) {
	req := minimalCreateHostRequest("target")
	saved := dockerRunner
	t.Cleanup(func() { dockerRunner = saved })
	dockerRunner = func(context.Context, ...string) ([]byte, error) {
		return []byte("invalid seccomp profile"), context.Canceled
	}
	w := &Worker{seccompPath: "invalid.json"}
	args, err := w.buildCreateArgs(req, "test", "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	err = w.runDocker(context.Background(), args...)
	if err == nil || strings.Contains(err.Error(), req.EntryPassword) || !strings.Contains(err.Error(), "invalid seccomp profile") {
		t.Fatal("创建失败应保留策略错误，且不应打印包含密码的命令行")
	}
}
