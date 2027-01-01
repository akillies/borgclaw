package main

import (
	"os"
	"strings"
)

// LanExpose returns true when the operator opts in to LAN-wide binding.
func LanExpose() bool {
	v := strings.TrimSpace(os.Getenv("BORGCLAW_BIND_LAN"))
	return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
}

// ResolveListenAddr picks the drone HTTP listen address (host:port).
func ResolveListenAddr(port string) string {
	if v := strings.TrimSpace(os.Getenv("BORGCLAW_LISTEN")); v != "" {
		return v
	}
	port = strings.TrimPrefix(port, ":")
	if LanExpose() {
		return ":" + port
	}
	return "127.0.0.1:" + port
}

// RPCBindHost returns the host flag for llama.cpp rpc-server.
func RPCBindHost() string {
	if v := strings.TrimSpace(os.Getenv("BORGCLAW_RPC_BIND")); v != "" {
		return v
	}
	if LanExpose() {
		return "0.0.0.0"
	}
	return "127.0.0.1"
}

// RpcWorkerEnabled is required before starting rpc-worker mode.
func RpcWorkerEnabled() bool {
	v := strings.TrimSpace(os.Getenv("BORGCLAW_ENABLE_RPC_WORKER"))
	return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
}