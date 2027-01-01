// LLM provider helpers (extracted for tests).

export function normalizeModelName(name) {
  return String(name || '').replace(/:latest$/i, '');
}

/**
 * Pick an Ollama model: preferred if installed, otherwise first available.
 */
export function pickOllamaModel(preferred, installedNames) {
  const preferredNorm = normalizeModelName(preferred);
  const installed = (installedNames || []).filter(Boolean);
  if (installed.length === 0) {
    return { model: preferredNorm || preferred, available: false, fallback: false };
  }
  const exact = installed.find((m) => normalizeModelName(m) === preferredNorm);
  if (exact) {
    return { model: exact, available: true, fallback: false };
  }
  return { model: installed[0], available: true, fallback: true };
}

export async function listOllamaModels(ollamaBase = 'http://127.0.0.1:11434') {
  try {
    const res = await fetch(`${ollamaBase.replace(/\/$/, '')}/api/tags`, {
      signal: AbortSignal.timeout(3000),
    });
    if (!res.ok) return [];
    const data = await res.json();
    return (data.models || []).map((m) => m.name).filter(Boolean);
  } catch {
    return [];
  }
}