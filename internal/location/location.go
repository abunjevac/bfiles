package location

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/abunjevac/bfiles/internal/icons"
)

// Kind is the kind of location a Spec describes.
type Kind int

// Location kinds.
const (
	Local Kind = iota
	Archive
	SSH
)

// Spec is a parsed location, not yet opened.
type Spec struct {
	Kind Kind
	// Path is the local directory, the local archive file, or the remote path
	// ("" means the remote home directory).
	Path string
	// Select names an entry to place the cursor on once the directory is listed.
	Select string
	// SSH target parts; Host may be an ssh_config alias.
	User string
	Host string
	Port int
}

// Target renders the SSH part as "[user@]host[:port]".
func (s Spec) Target() string {
	var sb strings.Builder

	if s.User != "" {
		sb.WriteString(s.User)
		sb.WriteByte('@')
	}

	sb.WriteString(s.Host)

	if s.Port != 0 && s.Port != 22 {
		sb.WriteByte(':')
		sb.WriteString(strconv.Itoa(s.Port))
	}

	return sb.String()
}

// homePrefix marks a home-relative remote path in the URL form, which otherwise
// only holds absolute paths.
const homePrefix = "/~"

// String renders the spec in a form ParseArg accepts. SSH specs use the canonical
// ssh://[user@]host[:port]/path form, with a home-relative path written as /~/rel
// (or /~ for the home directory itself), so that ParseArg(s.String()) == s.
func (s Spec) String() string {
	if s.Kind != SSH {
		return s.Path
	}

	u := url.URL{Scheme: "ssh", Host: s.Host, Path: s.Path}

	if strings.Contains(s.Host, ":") {
		u.Host = "[" + s.Host + "]"
	}

	if s.Port != 0 {
		u.Host += ":" + strconv.Itoa(s.Port)
	}

	if s.User != "" {
		u.User = url.User(s.User)
	}

	switch {
	case s.Path == "":
		u.Path = homePrefix
	case !strings.HasPrefix(s.Path, "/"):
		u.Path = homePrefix + "/" + s.Path
	}

	return u.String()
}

// ParseArg parses a command-line location. Relative local paths resolve against cwd.
//
//	/dir, dir, ./x.zip                   local directory or archive file
//	ssh://[user@]host[:port][/path]      SSH
//	ssh://[user@]host[:port]/~[/path]    SSH, path relative to the remote home
//	[user@]host:path                     scp-style SSH, when no such local path exists
//	user@host                            SSH home directory
func ParseArg(arg, cwd string) (Spec, error) {
	if arg == "" {
		return Spec{Kind: Local, Path: cwd}, nil
	}

	if strings.HasPrefix(arg, "ssh://") || strings.HasPrefix(arg, "sftp://") {
		return parseURL(arg)
	}

	local := expandHome(arg)

	if !filepath.IsAbs(local) {
		local = filepath.Join(cwd, local)
	}

	if fi, err := os.Stat(local); err == nil {
		return localSpec(filepath.Clean(local), fi.IsDir()), nil
	}

	if s, ok := parseSCP(arg); ok {
		return s, nil
	}

	return Spec{}, fmt.Errorf("location %q: no such file or directory", arg)
}

func localSpec(p string, isDir bool) Spec {
	switch {
	case isDir:
		return Spec{Kind: Local, Path: p}
	case icons.IsArchive(p):
		return Spec{Kind: Archive, Path: p}
	default:
		return Spec{Kind: Local, Path: filepath.Dir(p), Select: filepath.Base(p)}
	}
}

func parseURL(arg string) (Spec, error) {
	// a typed path may contain '#' and '?'; they are file name characters here
	u, err := url.Parse(strings.NewReplacer("#", "%23", "?", "%3F").Replace(arg))
	if err != nil {
		return Spec{}, fmt.Errorf("location %q: %w", arg, err)
	}

	if u.Hostname() == "" {
		return Spec{}, fmt.Errorf("location %q: missing host", arg)
	}

	s := Spec{Kind: SSH, Host: u.Hostname(), User: u.User.Username(), Path: u.Path}

	switch {
	case s.Path == homePrefix:
		s.Path = ""
	case strings.HasPrefix(s.Path, homePrefix+"/"):
		s.Path = s.Path[len(homePrefix)+1:]
	}

	if p := u.Port(); p != "" {
		port, err := strconv.Atoi(p)
		if err != nil || port <= 0 || port > 65535 {
			return Spec{}, fmt.Errorf("location %q: invalid port", arg)
		}

		s.Port = port
	}

	return s, nil
}

// parseSCP accepts "[user@]host:path" and "user@host". An IPv6 host is written in
// brackets ("[::1]:path"), or bare when nothing follows it ("user@2001:db8::1").
func parseSCP(arg string) (Spec, bool) {
	user, rest, hasUser := strings.Cut(arg, "@")
	if !hasUser || strings.ContainsAny(user, ":/[") {
		user, rest, hasUser = "", arg, false
	}

	host, after, ok := cutSCPHost(rest)
	if !ok || host == "" || strings.ContainsAny(host, "/ ") || (!hasUser && after == "") {
		return Spec{}, false
	}

	return Spec{Kind: SSH, User: user, Host: host, Path: strings.TrimPrefix(after, ":")}, true
}

// cutSCPHost splits "host[:path]" into the host and the rest, which is empty or
// starts with ':'.
func cutSCPHost(rest string) (string, string, bool) {
	switch {
	case strings.HasPrefix(rest, "["):
		host, after, ok := strings.Cut(rest[1:], "]")
		if !ok || (after != "" && after[0] != ':') {
			return "", "", false
		}

		return host, after, true
	case net.ParseIP(rest) != nil:
		return rest, "", true
	}

	i := strings.IndexByte(rest, ':')
	if i < 0 {
		i = len(rest)
	}

	return rest[:i], rest[i:], true
}

func expandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}

	return filepath.Join(home, p[1:])
}

// AbbrevHome replaces the home directory prefix of a local path with "~".
func AbbrevHome(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}

	if p == home {
		return "~"
	}

	if strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}

	return p
}
