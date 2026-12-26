package orbit

import "testing"

func TestDBRunValidation(t *testing.T) {
	if r := DBRun(DBRequest{Kind: "sqlite", Query: ""}); r.Err == "" {
		t.Fatal("empty query should error")
	}
	if r := DBRun(DBRequest{Kind: "oracle", Target: "x", Query: "select 1"}); r.Err == "" || !contains(r.Err, "不支持") {
		t.Fatalf("unsupported kind = %+v", r)
	}
	if r := DBRun(DBRequest{Kind: "postgres", Query: "select 1"}); r.Err == "" {
		t.Fatal("missing target should error")
	}
}

func TestMySQLArgs(t *testing.T) {
	args, env, err := mysqlArgs("mysql://alice:secret@db.local:3307/app")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-u", "alice", "-h", "db.local", "-P", "3307", "app", "--table"}
	if len(args) != len(want) {
		t.Fatalf("args = %v", args)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("args[%d]=%q want %q", i, args[i], want[i])
		}
	}
	if len(env) != 1 || env[0] != "MYSQL_PWD=secret" {
		t.Fatalf("env = %v", env)
	}
	if _, _, err := mysqlArgs(""); err == nil {
		t.Fatal("empty target should error")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
