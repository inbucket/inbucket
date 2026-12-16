package smtp

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/inbucket/inbucket/v3/pkg/test"
	"github.com/stretchr/testify/require"
)

// freeIPv6Addr returns a free loopback IPv6 address, or skips the test if IPv6 is unavailable.
func freeIPv6Addr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback unavailable: %v", err)
	}
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}

func TestListenIPv6(t *testing.T) {
	addr := freeIPv6Addr(t)
	server := setupSMTPServer(test.NewStore(), nil)
	server.config.Addr = addr
	server.config.Timeout = 5 * time.Second

	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	go server.Start(ctx, func() { close(ready) })
	t.Cleanup(func() {
		cancel()
		server.Drain()
	})

	select {
	case <-ready:
	case err := <-server.Notify():
		t.Fatalf("Server failed to start on %s: %v", addr, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Timed out waiting for server to start")
	}

	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()
	require.NoError(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
	greeting, err := bufio.NewReader(conn).ReadString('\n')
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(greeting, "220 "), "unexpected greeting %q", greeting)
}
