package main

import (
	"os"
	"testing"
)

func TestResolveListenAddrLoopbackDefault(t *testing.T) {
	t.Setenv("BORGCLAW_BIND_LAN", "")
	t.Setenv("BORGCLAW_LISTEN", "")
	if got := ResolveListenAddr("9091"); got != "127.0.0.1:9091" {
		t.Fatalf("expected loopback default, got %q", got)
	}
}

func TestResolveListenAddrLanExpose(t *testing.T) {
	t.Setenv("BORGCLAW_BIND_LAN", "1")
	t.Setenv("BORGCLAW_LISTEN", "")
	if got := ResolveListenAddr("9091"); got != ":9091" {
		t.Fatalf("expected LAN bind, got %q", got)
	}
}

func TestRPCBindHostDefault(t *testing.T) {
	t.Setenv("BORGCLAW_BIND_LAN", "")
	t.Setenv("BORGCLAW_RPC_BIND", "")
	if got := RPCBindHost(); got != "127.0.0.1" {
		t.Fatalf("expected 127.0.0.1, got %q", got)
	}
}

func TestRpcWorkerEnabled(t *testing.T) {
	os.Unsetenv("BORGCLAW_ENABLE_RPC_WORKER")
	if RpcWorkerEnabled() {
		t.Fatal("expected disabled by default")
	}
	t.Setenv("BORGCLAW_ENABLE_RPC_WORKER", "1")
	if !RpcWorkerEnabled() {
		t.Fatal("expected enabled when env set")
	}
}