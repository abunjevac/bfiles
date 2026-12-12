package sftpfs_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"

	"github.com/abunjevac/bfiles/internal/sshcfg"
	"github.com/abunjevac/bfiles/internal/vfs/sftpfs"
)

// jumpServer starts a server that counts the tunnels it forwards.
func jumpServer(t *testing.T) (int, *atomic.Int32) {
	t.Helper()

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	signer, err := ssh.NewSignerFromKey(priv)
	require.NoError(t, err)

	var forwards atomic.Int32

	return startServerCounting(t, &forwards, signer), &forwards
}

// jumpOptions loads an ssh config for ProxyJump aliases.
func jumpOptions(t *testing.T, config string) sftpfs.Options {
	t.Helper()

	p := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(p, []byte(config), 0o600))

	cfg, err := sshcfg.Load(p)
	require.NoError(t, err)

	opts := options(t)
	opts.ConfigForJump = cfg

	return opts
}

func hostBlock(alias string, port int, jump string) string {
	s := fmt.Sprintf("Host %s\n  HostName 127.0.0.1\n  Port %d\n  User test\n", alias, port)

	if jump != "" {
		s += "  ProxyJump " + jump + "\n"
	}

	return s
}

func TestProxyJumpChains(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		config func(a, b int) string
		jump   string
	}{
		{
			name:   "jump host with its own ProxyJump",
			config: func(a, b int) string { return hostBlock("ja", a, "") + hostBlock("jb", b, "ja") },
			jump:   "jb",
		},
		{
			name:   "comma list",
			config: func(a, b int) string { return hostBlock("ja", a, "") + hostBlock("jb", b, "") },
			jump:   "ja,jb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			portA, fwdA := jumpServer(t)
			portB, fwdB := jumpServer(t)
			portC := startServer(t)

			tgt := target(portC)
			tgt.ProxyJump = tt.jump

			f, err := sftpfs.Dial(context.Background(), tgt, &prompter{password: testPassword, trust: true}, jumpOptions(t, tt.config(portA, portB)))
			require.NoError(t, err)
			require.NoError(t, f.Close())

			require.Equal(t, int32(1), fwdA.Load(), "first hop forwards to the second")
			require.Equal(t, int32(1), fwdB.Load(), "second hop forwards to the target")
		})
	}
}

func TestProxyJumpLoopRefused(t *testing.T) {
	t.Parallel()

	portA, _ := jumpServer(t)
	portB, _ := jumpServer(t)

	tgt := target(startServer(t))
	tgt.ProxyJump = "ja"

	opts := jumpOptions(t, hostBlock("ja", portA, "jb")+hostBlock("jb", portB, "ja"))

	_, err := sftpfs.Dial(context.Background(), tgt, &prompter{password: testPassword, trust: true}, opts)
	require.ErrorContains(t, err, "ProxyJump loop")
}
