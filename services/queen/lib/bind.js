// Bind-address helpers (extracted for tests).

export function queenBindHost(env = process.env) {
  if (env.BORGCLAW_BIND_LAN === '1' || String(env.BORGCLAW_BIND_LAN).toLowerCase() === 'true') {
    return '0.0.0.0';
  }
  return env.QUEEN_BIND_HOST || '127.0.0.1';
}

export function dockerPortBinding(host, containerPort) {
  return `${host}:${containerPort}`;
}