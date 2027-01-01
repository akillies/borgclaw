import test from 'node:test';
import assert from 'node:assert/strict';
import { pickOllamaModel } from '../lib/llm.js';

test('pickOllamaModel uses installed model when default missing', () => {
  const picked = pickOllamaModel('phi4-mini', ['llama3.2:latest']);
  assert.equal(picked.available, true);
  assert.equal(picked.fallback, true);
  assert.equal(picked.model, 'llama3.2:latest');
});

test('pickOllamaModel prefers exact match', () => {
  const picked = pickOllamaModel('phi4-mini', ['phi4-mini:latest', 'llama3.2']);
  assert.equal(picked.fallback, false);
  assert.equal(picked.model, 'phi4-mini:latest');
});