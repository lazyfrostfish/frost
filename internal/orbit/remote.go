package orbit

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// SSHHost represents one Host entry of ~/.ssh/config.
type SSHHost struct {
	Name     string
	HostName string
	User     string
	Port     string
}

// ParseSSHConfig extracts concrete Host entries (wildcards skipped) from an
// OpenSSH client config. Later values for the same host override earlier ones.
func ParseSSHConfig(text string) []SSHHost {
	var hosts []SSHHost
	index := map[string]int{}
	var cur []string // active host names; nil outside a Host block
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.ToLower(fields[0])
		val := strings.TrimSpace(line[len(fields[0]):])
		switch key {
		case "host":
			cur = nil
			for _, alias := range fields[1:] {
				if strings.ContainsAny(alias, "*?") {
					continue
				}
				cur = append(cur, alias)
				if _, ok := index[alias]; !ok {
					index[alias] = len(hosts)
					hosts = append(hosts, SSHHost{Name: alias})
				}
			}
		case "hostname":
			for _, h := range cur {
				hosts[index[h]].HostName = val
			}
		case "user":
			for _, h := range cur {
				hosts[index[h]].User = val
			}
		case "port":
			for _, h := range cur {
				hosts[index[h]].Port = val
			}
		}
	}
	return hosts
}

// SSHConfigHosts reads ~/.ssh/config and returns its concrete host aliases.
func SSHConfigHosts() []SSHHost {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(home, ".ssh", "config"))
	if err != nil {
		return nil
	}
	return ParseSSHConfig(string(data))
}

// WSLDistros lists installed WSL distributions on Windows; on other systems
// it returns nil.
func WSLDistros() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	out, err := exec.Command("wsl.exe", "-l", "-q").Output()
	if err != nil {
		return nil
	}
	// wsl.exe -l -q emits UTF-16LE strings with embedded NUL bytes.
	text := strings.ReplaceAll(string(out), "\x00", "")
	var distros []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		name := strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if name == "" || seen[name] || strings.Contains(name, "WSL") && strings.Contains(name, "版本") {
			continue
		}
		seen[name] = true
		distros = append(distros, name)
	}
	return distros
}
