//go:build unix

package blocker

func defaultHostsPath() string {
	return "/etc/hosts"
}
