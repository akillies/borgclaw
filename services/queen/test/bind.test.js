import test from 'node:test';
import assert from 'node:assert/strict';
import { queenBindHost } from '../lib/bind.js';

test('queen binds to loopback by default', () => {
  assert.equal(queenBindHost({}), '127.0.0.1');
});

test('queen binds to all interfaces when BORGCLAW_BIND_LAN=1', () => {
  assert.equal(queenBindHost({ BORGCLAW_BIND_LAN: '1' }), '0.0.0.0');
});