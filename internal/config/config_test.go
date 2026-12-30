package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

// loadYaml 从指定路径加载配置，返回解析后的 Config。
func loadYaml(t *testing.T, path string) Config {
	t.Helper()
	var c Config
	if err := conf.LoadConfig(path, &c); err != nil {
		t.Fatalf("load config %s: %v", path, err)
	}
	return c
}

// TestDevServerConfigKeys 校验 etc/chaininteractive.yaml 的 DevServer 键名与
// go-zero devserver.Config 实际字段一致（回归：历史版本误写 Enable，属静默无效键）。
func TestDevServerConfigKeys(t *testing.T) {
	c := loadYaml(t, filepath.Join("..", "..", "etc", "chaininteractive.yaml"))

	if !c.DevServer.Enabled {
		t.Errorf("DevServer.Enabled = false, want true")
	}
	if c.DevServer.Port != 6061 {
		t.Errorf("DevServer.Port = %d, want 6061", c.DevServer.Port)
	}
	if c.DevServer.HealthPath != "/healthz" {
		t.Errorf("DevServer.HealthPath = %q, want /healthz", c.DevServer.HealthPath)
	}
	if c.DevServer.MetricsPath != "/metrics" {
		t.Errorf("DevServer.MetricsPath = %q, want /metrics", c.DevServer.MetricsPath)
	}
}

// TestDevServerEnabledFalseTakesEffect 验证 Enabled=false 真正生效。
// 修正前 yaml 写的是无效键 Enable，false 从未生效过（靠 default=true 兜底）。
func TestDevServerEnabledFalseTakesEffect(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "etc", "chaininteractive.yaml"))
	if err != nil {
		t.Fatalf("read yaml: %v", err)
	}
	disabled := strings.Replace(string(src), "Enabled: true", "Enabled: false", 1)
	if disabled == string(src) {
		t.Fatal("Enabled: true not found in yaml, test fixture broken")
	}

	tmp := filepath.Join(t.TempDir(), "chaininteractive.yaml")
	if err := os.WriteFile(tmp, []byte(disabled), 0o600); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	c := loadYaml(t, tmp)
	if c.DevServer.Enabled {
		t.Error("DevServer.Enabled = true, want false (key mapping not effective)")
	}
}
