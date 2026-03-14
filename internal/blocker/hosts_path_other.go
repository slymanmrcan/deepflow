//go:build !unix && !windows

package blocker

func defaultHostsPath() string {
	return "/etc/hosts"
}
