import test from 'node:test';
import assert from 'node:assert/strict';
import { haltRemoteNodes } from '../lib/halt.js';

test('halt sends Authorization and reports failure on 401', async () => {
  const nodes = new Map([
    ['drone-1', { addr: '127.0.0.1:9091' }],
  ]);
  const headersSeen = [];
  const result = await haltRemoteNodes(nodes, 'hive-secret', async (_url, init) => {
    headersSeen.push(init.headers?.Authorization);
    return { ok: false, status: 401 };
  });

  assert.equal(headersSeen[0], 'Bearer hive-secret');
  assert.equal(result.results[0].status, 'failed');
  assert.equal(result.allHalted, false);
});