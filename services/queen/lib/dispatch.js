// Drone selection for task dispatch (extracted for tests).

/**
 * @param {Map<string, object>} nodes
 * @param {{ queenNodeId: string, onlineThresholdMs: number, now?: number, requiredDomain?: string }} opts
 * @returns {{ targetId: string, targetNode: object } | null}
 */
export function selectDroneForDispatch(nodes, opts) {
  const now = opts.now ?? Date.now();
  const threshold = now - opts.onlineThresholdMs;

  let candidates = [...nodes.entries()].filter(([nodeId, node]) => {
    if (nodeId === opts.queenNodeId) return false;
    if (node.config?.role === 'queen') return false;
    if (node.mode === 'rpc-worker') return false;
    if (!node.lastHeartbeat || node.lastHeartbeat.getTime() < threshold) return false;
    if (node.status === 'draining' || node.status === 'offline') return false;
    return true;
  });

  if (opts.requiredDomain) {
    candidates = candidates.filter(([, node]) =>
      Array.isArray(node.knowledge_domains) && node.knowledge_domains.includes(opts.requiredDomain)
    );
  }

  if (candidates.length === 0) return null;

  candidates.sort(([, a], [, b]) => {
    const aSlots = a.capacity?.available_slots ?? 1;
    const bSlots = b.capacity?.available_slots ?? 1;
    const aQueue = a.capacity?.queue_depth ?? 0;
    const bQueue = b.capacity?.queue_depth ?? 0;
    if (bSlots !== aSlots) return bSlots - aSlots;
    return aQueue - bQueue;
  });

  const [targetId, targetNode] = candidates[0];
  return { targetId, targetNode };
}