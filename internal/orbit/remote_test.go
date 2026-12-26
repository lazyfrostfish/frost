package orbit

import "testing"

func TestParseSSHConfig(t *testing.T) {
	cfg := `# global
Host prod
  HostName prod.example.com
  User deploy
  Port 2222

Host db staging
  HostName db.internal
  User root

Host *.example.com
  User ignored

Host prod
  User override
`
	hosts := ParseSSHConfig(cfg)
	if len(hosts) != 3 {
		t.Fatalf("got %d hosts: %+v", len(hosts), hosts)
	}
	byName := map[string]SSHHost{}
	for _, h := range hosts {
		byName[h.Name] = h
	}
	prod := byName["prod"]
	if prod.HostName != "prod.example.com" || prod.Port != "2222" || prod.User != "override" {
		t.Fatalf("prod = %+v", prod)
	}
	if db := byName["db"]; db.HostName != "db.internal" || db.User != "root" {
		t.Fatalf("db = %+v", db)
	}
	if st := byName["staging"]; st.HostName != "db.internal" {
		t.Fatalf("staging = %+v", st)
	}
	if _, ok := byName["*.example.com"]; ok {
		t.Fatal("wildcard host should be skipped")
	}
}

func TestTerminalCommandWSL(t *testing.T) {
	if got := terminalCommand("wsl"); got != "wsl.exe" {
		t.Fatalf("wsl = %q", got)
	}
	if got := terminalCommand("wsl:Ubuntu-22.04"); got != "wsl.exe -d Ubuntu-22.04" {
		t.Fatalf("wsl distro = %q", got)
	}
	if got := terminalCommand("ssh:prod"); got != "ssh prod" {
		t.Fatalf("ssh = %q", got)
	}
}
