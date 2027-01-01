import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const src = readFileSync(join(root, 'index.js'), 'utf8');

test('MCP server does not expose approve or reject tools', () => {
  assert.ok(!src.includes("name: 'borgclaw_approve'"));
  assert.ok(!src.includes("name: 'borgclaw_reject'"));
  assert.ok(!src.includes('borgclaw_approve('));
  assert.ok(!src.includes('borgclaw_reject('));
});