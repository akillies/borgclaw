import test from 'node:test';
import assert from 'node:assert/strict';
import { selectDroneForDispatch } from '../lib/dispatch.js';

test('dispatch skips queen registry entry and picks drone with addr', () => {
  const now = Date.now();
  const nodes = new Map([
    ['queen', {
      lastHeartbeat: new Date(now),
      status: 'online',
      config: { role: 'queen' },
      addr: undefined,
    }],
    ['drone-abcd', {
      lastHeartbeat: new Date(now),
      status: 'online',
      addr: '127.0.0.1:9091',
      capacity: { available_slots: 2, queue_depth: 0 },
    }],
  ]);

  const picked = selectDroneForDispatch(nodes, {
    queenNodeId: 'queen',
    onlineThresholdMs: 120_000,
    now,
  });

  assert.equal(picked?.targetId, 'drone-abcd');
});