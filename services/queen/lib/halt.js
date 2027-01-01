// Remote drone halt helpers (extracted for tests).

/**
 * @param {Map<string, object>} nodes
 * @param {string} hiveSecret
 * @param {(url: string, init: object) => Promise<Response>} fetchImpl
 */
export async function haltRemoteNodes(nodes, hiveSecret, fetchImpl) {
  const results = [];
  for (const [nodeId, node] of nodes) {
    node.status = 'halted';
    const addr = node.addr || node.config?.addr;
    if (!addr) {
      results.push({ node_id: nodeId, status: 'no_addr' });
      continue;
    }

    const nodeUrl = `http://${String(addr).replace(/^:/, 'localhost')}`;
    try {
      const resp = await fetchImpl(`${nodeUrl}/contribution`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${hiveSecret}`,
        },
        body: JSON.stringify({ level: 0 }),
        signal: AbortSignal.timeout(3000),
      });
      if (resp.ok) {
        results.push({ node_id: nodeId, status: 'halted' });
      } else {
        results.push({ node_id: nodeId, status: 'failed', http_status: resp.status });
      }
    } catch (err) {
      results.push({ node_id: nodeId, status: 'unreachable', error: err.message });
    }
  }
  const haltedCount = results.filter((r) => r.status === 'halted').length;
  const allHalted = results.every((r) => r.status === 'halted' || r.status === 'no_addr');
  return { results, haltedCount, allHalted };
}