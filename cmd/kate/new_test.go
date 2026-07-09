package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// 生成类测试较重（每组合一次 tidy+vendor+build），本地快循环用 go test -short 跳过，CI 全跑。

func repoRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func runIn(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// TestNew_AllCombos 对每个原型的组件全组合真实生成 + go build/vet：
// service 2^3、cli 2^2（cli 无 grpc 组件）。锚注释裁剪的"删除后必可编译"承诺由本矩阵兜底
// （中间组合的悬挂引用在这里红灯）。
func TestNew_AllCombos(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy generation matrix; skipped with -short")
	}
	t.Setenv("KATE_NEW_REPLACE", repoRoot(t))

	bools := []bool{false, true}
	for _, kind := range validKinds() {
		for _, grpc := range bools {
			if grpc && kind == kindCLI {
				continue // cli 原型不提供 grpc 组件
			}
			for _, mysql := range bools {
				for _, redis := range bools {
					kind, grpc, mysql, redis := kind, grpc, mysql, redis
					name := fmt.Sprintf("kind=%s,grpc=%v,mysql=%v,redis=%v", kind, grpc, mysql, redis)
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						dir := filepath.Join(t.TempDir(), "proj")
						// 裸 module 名与域名形态轮换覆盖（lax 校验的两种真实用法）。
						module := "genproj"
						if grpc {
							module = "example.com/gen/svc"
						}
						args := []string{
							module, "-dir", dir, "-git=false", "-kind", kind,
							fmt.Sprintf("-mysql=%v", mysql),
							fmt.Sprintf("-redis=%v", redis),
						}
						if kind == kindService {
							args = append(args, fmt.Sprintf("-grpc=%v", grpc))
						}
						if err := runNew(args); err != nil {
							t.Fatalf("runNew: %v", err)
						}
						// runNew 自身已跑 go build（硬合同）；再补 vet。
						runIn(t, dir, "go", "vet", "./...")
						assertCleanScaffold(t, dir, kind)
					})
				}
			}
		}
	}
}

// assertCleanScaffold 断言生成产物没有任何模板痕迹残留，且形态符合其原型。
func assertCleanScaffold(t *testing.T, dir, kind string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err != nil {
		t.Errorf(".gitignore missing (embed dotfile rename broken): %v", err)
	}
	var leftovers []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && (d.Name() == "vendor" || d.Name() == ".git") {
				return filepath.SkipDir
			}
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		if strings.Contains(s, "kate:begin") || strings.Contains(s, "kate:end") {
			leftovers = append(leftovers, p+": anchor")
		}
		// 任一原型的模板前缀都不该出现：既查自身残留，也查跨树误引用。
		for _, k := range validKinds() {
			if strings.Contains(s, templateModule(k)) {
				leftovers = append(leftovers, p+": template module path ("+k+")")
			}
		}
		return nil
	})
	if len(leftovers) > 0 {
		t.Errorf("template traces left in scaffold:\n%s", strings.Join(leftovers, "\n"))
	}

	// 原型形态：cli 是"跑完即退"，不该带常驻服务那一支。
	if kind == kindCLI {
		for _, sub := range []string{"httpsrv", "grpcsrv", "profiling"} {
			if _, err := os.Stat(filepath.Join(dir, sub)); err == nil {
				t.Errorf("cli scaffold must not contain %s/", sub)
			}
		}
	}
}

// TestNew_HTTPOnlySmoke 最小 http-only 变体的运行级烟测：
// 真实走 scripts/build.sh dev → outputs/bin/<app> start → GET /hello，防"能编译但跑不起来"。
func TestNew_HTTPOnlySmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("runtime smoke; skipped with -short")
	}
	t.Setenv("KATE_NEW_REPLACE", repoRoot(t))

	dir := filepath.Join(t.TempDir(), "smokesvc")
	if err := runNew([]string{
		"smokesvc", "-dir", dir, "-git=false",
		"-grpc=false", "-mysql=false", "-redis=false",
	}); err != nil {
		t.Fatalf("runNew: %v", err)
	}

	// 避开本机常用端口。
	conf := filepath.Join(dir, "scripts/conf/dev.ini")
	b, err := os.ReadFile(conf)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), "addr = :8080", "addr = :18098", 1)
	s = strings.Replace(s, "port = 18000", "port = 18019", 1)
	if err := os.WriteFile(conf, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}

	// 构建环境显式剔除 GOROOT：验证 build.sh 的 PATH 回退分支（用户机常无 GOROOT）。
	var buildEnv []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOROOT=") {
			buildEnv = append(buildEnv, kv)
		}
	}

	help := exec.Command("./scripts/build.sh", "--help")
	help.Dir = dir
	help.Env = buildEnv
	if out, err := help.CombinedOutput(); err != nil || !strings.Contains(string(out), "Usage:") {
		t.Fatalf("build.sh --help: err=%v out=%s", err, out)
	}
	bad := exec.Command("./scripts/build.sh", "staging")
	bad.Dir = dir
	bad.Env = buildEnv
	if err := bad.Run(); err == nil {
		t.Fatal("build.sh with unknown env must exit non-zero")
	}

	build := exec.Command("./scripts/build.sh", "dev")
	build.Dir = dir
	build.Env = buildEnv
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build.sh dev: %v\n%s", err, out)
	}

	srv := exec.Command(filepath.Join(dir, "outputs/bin/smokesvc"), "start")
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = srv.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _, _ = srv.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			_ = srv.Process.Kill()
		}
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get("http://127.0.0.1:18098/hello")
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET /hello status = %d", resp.StatusCode)
			}
			return // 200 即烟测通过（envelope 断言由模板自带的 httpsrv 单测覆盖）
		}
		if time.Now().After(deadline) {
			t.Fatalf("service did not become ready: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func TestParseNewArgs_FlagPositionMix(t *testing.T) {
	opts, err := parseNewArgs([]string{"dw-sync2", "-grpc", "-redis=false"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.module != "dw-sync2" || opts.appName != "dw-sync2" || opts.dir != "./dw-sync2" {
		t.Errorf("defaults wrong: %+v", opts)
	}
	if !opts.components["grpc"] || opts.components["redis"] || !opts.components["mysql"] {
		t.Errorf("components wrong: %+v", opts.components)
	}

	opts2, err := parseNewArgs([]string{"-name", "api", "github.com/acme/payment-api"})
	if err != nil {
		t.Fatal(err)
	}
	if opts2.appName != "api" || opts2.module != "github.com/acme/payment-api" {
		t.Errorf("flag-first parse wrong: %+v", opts2)
	}
	if opts2.kind != kindService {
		t.Errorf("kind = %q, want %q by default (backward compatible)", opts2.kind, kindService)
	}
}

func TestParseNewArgs_Kind(t *testing.T) {
	opts, err := parseNewArgs([]string{"mytool", "-kind", "cli", "-mysql=false"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.kind != kindCLI {
		t.Errorf("kind = %q, want %q", opts.kind, kindCLI)
	}
	if _, ok := opts.components["grpc"]; ok {
		t.Error("cli archetype must not carry a grpc component")
	}
	if opts.components["mysql"] || !opts.components["redis"] {
		t.Errorf("components wrong: %+v", opts.components)
	}

	if _, err := parseNewArgs([]string{"mytool", "-kind", "cli", "-grpc"}); err == nil {
		t.Error("-grpc with -kind cli must be rejected")
	}
	if _, err := parseNewArgs([]string{"mytool", "-kind", "bogus"}); err == nil {
		t.Error("invalid -kind must be rejected")
	}
}

// sharedTemplateFiles 是两棵原型树之间必须逐字节保持一致的"管道"文件。
//
// 复制而非抽出公共层是刻意的：模板是**参考实现**，不是 DRY 库；引入 overlay 合并
// 只为省下这几个稳定文件，机制成本与失败模式都更大。代价用本断言兑现——把重复
// 从隐患变成被 CI 检查的不变量。比较前归一化各自的模板 import 前缀（它天然随树不同）。
var sharedTemplateFiles = []string{
	"app/kateapp/cmd/cmd_version.go",
	"config/db.go",
	"config/redis.go",
	"model/init.go",
	"model/README.md",
	"Makefile",
	"gitignore",
}

func TestTemplateTrees_SharedFilesIdentical(t *testing.T) {
	norm := func(kind, rel string) string {
		t.Helper()
		b, err := templateFS.ReadFile(templateRoot(kind) + "/" + rel)
		if err != nil {
			t.Fatalf("read %s/%s: %v", kind, rel, err)
		}
		return strings.ReplaceAll(string(b), templateModule(kind), "<TEMPLATE_MODULE>")
	}
	for _, rel := range sharedTemplateFiles {
		rel := rel
		t.Run(rel, func(t *testing.T) {
			if svc, cli := norm(kindService, rel), norm(kindCLI, rel); svc != cli {
				t.Errorf("%s drifted between service and cli trees", rel)
			}
		})
	}
}

// TestNew_CLISmoke 最小 cli 变体的运行级烟测：
// build.sh dev → outputs/bin/<app> hello → 退出码 0 + 预期 stdout，防"能编译但跑不起来"。
// 组件全关：model.Init 会急切连 mysql（连不上即 Fatal），烟测不依赖任何外部实例。
func TestNew_CLISmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("runtime smoke; skipped with -short")
	}
	t.Setenv("KATE_NEW_REPLACE", repoRoot(t))

	dir := filepath.Join(t.TempDir(), "smokecli")
	if err := runNew([]string{
		"smokecli", "-dir", dir, "-git=false", "-kind", kindCLI,
		"-mysql=false", "-redis=false",
	}); err != nil {
		t.Fatalf("runNew: %v", err)
	}

	// 构建环境显式剔除 GOROOT：验证 build.sh 的 PATH 回退分支（用户机常无 GOROOT）。
	var buildEnv []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOROOT=") {
			buildEnv = append(buildEnv, kv)
		}
	}
	build := exec.Command("./scripts/build.sh", "dev")
	build.Dir = dir
	build.Env = buildEnv
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build.sh dev: %v\n%s", err, out)
	}

	// 不传 --config：默认路径 = Dir(Dir(exe))/conf/<app>.ini，依赖 outputs/bin 这层目录。
	out, err := exec.Command(filepath.Join(dir, "outputs/bin/smokecli"), "hello").CombinedOutput()
	if err != nil {
		t.Fatalf("hello: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "hello from smokecli") {
		t.Errorf("hello output = %q, want it to contain %q", out, "hello from smokecli")
	}
}
