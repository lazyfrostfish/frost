package orbit

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DBRequest is one query sent through a local database CLI.
type DBRequest struct {
	Kind      string `json:"kind"`   // sqlite | postgres | mysql
	Target    string `json:"target"` // file path or connection string
	Query     string `json:"query"`
	TimeoutMs int    `json:"timeoutMs,omitempty"`
}

// DBResult is the captured output of the client binary.
type DBResult struct {
	Output     string `json:"output"`
	Err        string `json:"err,omitempty"`
	DurationMs int64  `json:"durationMs"`
	Command    string `json:"command"`
}

// DBRun executes req with the installed CLI client (sqlite3, psql or mysql).
func DBRun(req DBRequest) DBResult {
	start := time.Now()
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	query := strings.TrimSpace(req.Query)
	if kind == "" {
		kind = "sqlite"
	}
	if query == "" {
		return DBResult{Err: "请输入 SQL 语句"}
	}
	var bin string
	var args []string
	var extraEnv []string
	switch kind {
	case "sqlite":
		bin = "sqlite3"
		target := strings.TrimSpace(req.Target)
		if target == "" {
			target = ":memory:"
		}
		args = []string{target, "-header", "-column", query}
	case "postgres", "postgresql", "psql":
		bin = "psql"
		target := strings.TrimSpace(req.Target)
		if target == "" {
			return DBResult{Err: "请输入 Postgres 连接串（如 postgres://user:pass@host:5432/db）"}
		}
		args = []string{target, "-X", "-P", "pager=off", "-c", query}
	case "mysql":
		bin = "mysql"
		mArgs, env, err := mysqlArgs(req.Target)
		if err != nil {
			return DBResult{Err: err.Error()}
		}
		args = append(mArgs, "-e", query)
		extraEnv = append(extraEnv, env...) // MYSQL_PWD keeps the password off argv
	default:
		return DBResult{Err: "不支持的数据库类型: " + req.Kind}
	}
	if _, err := exec.LookPath(bin); err != nil {
		return DBResult{Err: fmt.Sprintf("找不到 %s，请先安装对应命令行客户端", bin)}
	}
	if req.TimeoutMs <= 0 || req.TimeoutMs > 120000 {
		req.TimeoutMs = 30000
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(req.TimeoutMs)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	elapsed := time.Since(start).Milliseconds()
	res := DBResult{Output: buf.String(), DurationMs: elapsed, Command: bin}
	if len(res.Output) > 4<<20 {
		res.Output = res.Output[:4<<20] + "\n…（输出过长，已截断）"
	}
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			res.Err = "查询超时"
		} else {
			res.Err = err.Error()
		}
	}
	return res
}

func mysqlArgs(target string) ([]string, []string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, nil, fmt.Errorf("请输入 MySQL 连接串（如 mysql://user:pass@host:3306/db）")
	}
	raw := target
	if !strings.Contains(raw, "://") {
		raw = "mysql://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, nil, fmt.Errorf("无效的 MySQL 连接串: %s", target)
	}
	var args []string
	var env []string
	if u.User != nil {
		if name := u.User.Username(); name != "" {
			args = append(args, "-u", name)
		}
		if pass, ok := u.User.Password(); ok {
			env = append(env, "MYSQL_PWD="+pass)
		}
	}
	if host := u.Hostname(); host != "" {
		args = append(args, "-h", host)
	}
	if port := u.Port(); port != "" {
		args = append(args, "-P", port)
	}
	if db := strings.TrimPrefix(u.Path, "/"); db != "" {
		args = append(args, db)
	}
	args = append(args, "--table")
	return args, env, nil
}
