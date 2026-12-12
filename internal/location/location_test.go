package location_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abunjevac/bfiles/internal/location"
)

const host = "nas"

func TestParseArg(t *testing.T) {
	t.Parallel()

	cwd := t.TempDir()

	require.NoError(t, os.Mkdir(filepath.Join(cwd, "sub"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cwd, "a.zip"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(cwd, "notes.txt"), nil, 0o600))

	tests := []struct {
		arg  string
		want location.Spec
	}{
		{"", location.Spec{Kind: location.Local, Path: cwd}},
		{"sub", location.Spec{Kind: location.Local, Path: filepath.Join(cwd, "sub")}},
		{"./sub/", location.Spec{Kind: location.Local, Path: filepath.Join(cwd, "sub")}},
		{cwd, location.Spec{Kind: location.Local, Path: cwd}},
		{"a.zip", location.Spec{Kind: location.Archive, Path: filepath.Join(cwd, "a.zip")}},
		{"notes.txt", location.Spec{Kind: location.Local, Path: cwd, Select: "notes.txt"}},
		{"ssh://pi@nas:2222/srv", location.Spec{Kind: location.SSH, User: "pi", Host: host, Port: 2222, Path: srvPath}},
		{"sftp://nas", location.Spec{Kind: location.SSH, Host: host}},
		{"ssh://nas/dir#1?x", location.Spec{Kind: location.SSH, Host: host, Path: "/dir#1?x"}},
		{"pi@nas:/srv/media", location.Spec{Kind: location.SSH, User: "pi", Host: host, Path: "/srv/media"}},
		{"nas:logs", location.Spec{Kind: location.SSH, Host: host, Path: logsPath}},
		{"pi@nas", location.Spec{Kind: location.SSH, User: "pi", Host: host}},
		{"[::1]:/srv", location.Spec{Kind: location.SSH, Host: "::1", Path: srvPath}},
		{"pi@[fe80::1]:logs", location.Spec{Kind: location.SSH, User: "pi", Host: "fe80::1", Path: logsPath}},
		{"pi@2001:db8::1", location.Spec{Kind: location.SSH, User: "pi", Host: "2001:db8::1"}},
		{"nas:a:b", location.Spec{Kind: location.SSH, Host: host, Path: "a:b"}},
	}

	for _, tc := range tests {
		got, err := location.ParseArg(tc.arg, cwd)
		require.NoError(t, err, tc.arg)

		require.Equal(t, tc.want, got, tc.arg)
	}
}

func TestParseArgErrors(t *testing.T) {
	t.Parallel()

	cwd := t.TempDir()

	for _, arg := range []string{"missing-dir", "ssh://", "ssh://h:99999/x", "./x:y", "[::1", "[::1]x", "pi@"} {
		_, err := location.ParseArg(arg, cwd)
		require.Error(t, err, arg)
	}
}

func TestTargetString(t *testing.T) {
	t.Parallel()

	s := location.Spec{Kind: location.SSH, User: "pi", Host: host, Port: 2222, Path: srvPath}

	require.Equal(t, "pi@nas:2222", s.Target())
	require.Equal(t, "ssh://pi@nas:2222/srv", s.String())

	s.Port = 22

	require.Equal(t, "pi@nas", s.Target())
}
