package web

import (
	"encoding/hex"
	"net"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/notify"
)

// samePerson says whether the browser behind r runs as the user this process
// does, or as root, who reads every file anyway. Only Linux says who holds a
// connection. Under WSL the browser is on Windows, where that cannot be known:
// there, and on the other systems, everybody on the computer counts.
var samePerson = func(r *http.Request) bool {
	if runtime.GOOS != "linux" || notify.IsWSL() {
		return true
	}
	local, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if local == nil {
		return false
	}
	for _, file := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		if uid, ok := holderOf(string(raw), r.RemoteAddr, local.String()); ok {
			return uid == 0 || uid == os.Getuid()
		}
	}
	return false
}

// holderOf is the user holding the socket from one address to another in a table
// of /proc/net/tcp. A socket its program has closed is nobody's: the table names
// root for it, and an inode of 0.
func holderOf(table, from, to string) (uid int, ok bool) {
	for _, line := range strings.Split(table, "\n") {
		f := strings.Fields(line)
		if len(f) < 10 || f[9] == "0" || procAddr(f[1]) != normalAddr(from) || procAddr(f[2]) != normalAddr(to) {
			continue
		}
		uid, err := strconv.Atoi(f[7])
		return uid, err == nil
	}
	return 0, false
}

// procAddr reads "0100007F:1CFC", an address as /proc/net/tcp writes it: each
// four bytes in this machine's order, little-endian wherever jaira is built for.
func procAddr(s string) string {
	host, port, _ := strings.Cut(s, ":")
	ip, err := hex.DecodeString(host)
	n, errPort := strconv.ParseUint(port, 16, 16)
	if err != nil || errPort != nil || len(ip) != 4 && len(ip) != 16 {
		return ""
	}
	for i := 0; i < len(ip); i += 4 {
		slices.Reverse(ip[i : i+4])
	}
	return net.JoinHostPort(net.IP(ip).String(), strconv.FormatUint(n, 10))
}

func normalAddr(s string) string {
	host, port, err := net.SplitHostPort(s)
	ip := net.ParseIP(host)
	if err != nil || ip == nil {
		return s
	}
	return net.JoinHostPort(ip.String(), port)
}
