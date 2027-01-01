import { CreateWebWorkerMLCEngine } from "@mlc-ai/web-llm";
import type { MLCEngineInterface } from "@mlc-ai/web-llm";

// ── Model registry ────────────────────────────────────────────────────────────
// Add new models here as they're released. size is approximate download in MB.

export interface ModelRecord {
  id: string;
  label: string;
  sizeMB: number;
  description: string;
}

export const MODELS: ModelRecord[] = [
  {
    id: "Llama-3.2-1B-Instruct-q4f16_1-MLC",
    label: "Llama 3.2 1B (~879MB)",
    sizeMB: 879,
    description: "Good balance of speed and quality",
  },
  {
    id: "LFM2.5-1.2B-Instruct-q4f16_1-MLC",
    label: "LFM2.5 1.2B (~1001MB)",
    sizeMB: 1001,
    description: "Newer model family, optimized for on-device use",
  },
];

export const DEFAULT_MODEL = MODELS[0].id; // Llama 1B

// ── Types ─────────────────────────────────────────────────────────────────────

export interface LLMSession {
  /** onChunk receives the full accumulated text so far. */
  prompt(text: string, onChunk: (fullText: string) => void): Promise<string>;
  /** Stops an in-progress generation; the prompt resolves with partial text. */
  cancel(): void;
  destroy(): void;
}

/** Sentinel error: an in-progress creation was canceled by the user. */
export class LLMCanceledError extends Error {
  constructor() {
    super("canceled");
    this.name = "LLMCanceledError";
  }
}

let pendingCreationCancel: (() => void) | null = null;

/** Best-effort cancel of an in-progress createSession (runtime check / model load). */
export function cancelPendingCreation(): boolean {
  if (!pendingCreationCancel) return false;
  const cancel = pendingCreationCancel;
  pendingCreationCancel = null;
  cancel();
  return true;
}

// ── Cache helpers ─────────────────────────────────────────────────────────────

/**
 * Returns the approximate total size in MB of cached WebLLM model data,
 * and which model IDs appear to be cached.
 */
export async function getCachedModels(): Promise<{ modelId: string; sizeMB: number }[]> {
  if (!("caches" in window)) return [];
  try {
    const cacheNames = await caches.keys();
    const webllmCaches = cacheNames.filter(n => n.startsWith("webllm/"));
    const results: { modelId: string; sizeMB: number }[] = [];

    for (const name of webllmCaches) {
      const cache = await caches.open(name);
      const keys = await cache.keys();
      let bytes = 0;
      for (const req of keys) {
        const res = await cache.match(req);
        if (res) {
          const blob = await res.blob();
          bytes += blob.size;
        }
      }
      // Cache name is like "webllm/Llama-3.2-1B-Instruct-q4f16_1-MLC"
      const modelId = name.replace("webllm/", "");
      results.push({ modelId, sizeMB: Math.round(bytes / 1024 / 1024) });
    }
    return results;
  } catch {
    return [];
  }
}

/**
 * Delete all WebLLM model caches, or a specific model by ID.
 */
export async function deleteCachedModels(modelId?: string): Promise<void> {
  if (!("caches" in window)) return;
  const cacheNames = await caches.keys();
  const targets = modelId
    ? cacheNames.filter(n => n === `webllm/${modelId}`)
    : cacheNames.filter(n => n.startsWith("webllm/"));
  await Promise.all(targets.map(n => caches.delete(n)));
  // Also reset the engine so next use re-downloads
  webllmEngine = null;
}

// ── window.ai ─────────────────────────────────────────────────────────────────

function getLanguageModelAPI(): any | null {
  const w = window as any;
  return w.LanguageModel ?? w.ai?.languageModel ?? null;
}

/**
 * Chrome built-in Gemini session. The spec requires system text as
 * `initialPrompts: [{ role: "system", content }]` — a top-level `systemPrompt` field
 * is not part of the Prompt API and is ignored, which produced empty-context replies.
 * @see https://github.com/webmachinelearning/prompt-api/blob/main/README.md#system-prompts
 */
async function tryChromePromptAPI(
  systemPrompt: string,
  onProgress?: (msg: string) => void,
): Promise<LLMSession | null> {
  const api = getLanguageModelAPI();
  if (!api) return null;

  const options = {
    expectedInputs: [{ type: "text", languages: ["en"] }],
    expectedOutputs: [{ type: "text", languages: ["en"] }],
  };

  let canceled = false;
  let rejectCancel: (() => void) | null = null;
  const cancelPromise = new Promise<never>((_, reject) => {
    rejectCancel = () => reject(new LLMCanceledError());
  });
  cancelPromise.catch(() => {});
  pendingCreationCancel = () => {
    canceled = true;
    rejectCancel!();
  };

  try {
    const avail: string = await Promise.race([
      api.availability(options).catch(() => "unavailable"),
      cancelPromise,
    ]);
    if (avail === "unavailable" || avail === "no") return null;

    const createPromise = api.create({
      ...options,
      initialPrompts: [{ role: "system", content: systemPrompt }],
      monitor: (m: any) => {
        m.addEventListener("downloadprogress", (e: any) => {
          const total = Number(e?.total) || 0;
          const loaded = Number(e?.loaded) || 0;
          const pct = total > 0 ? Math.round((loaded / total) * 100) : 0;
          onProgress?.(`Downloading built-in model: ${pct}%`);
        });
      },
    }).catch((e: unknown) => {
      console.warn("[chrome-ai] create failed:", e);
      return null;
    });
    createPromise.then((s: any) => {
      if (canceled && s && typeof s.destroy === "function") s.destroy();
    });

    const session = await Promise.race([createPromise, cancelPromise]);
    if (!session) return null;

    let controller: AbortController | null = null;

    return {
      async prompt(text, onChunk) {
        controller = new AbortController();
        const stream = session.promptStreaming(text, { signal: controller.signal });
        let full = "";
        try {
          for await (const chunk of stream) {
            const piece = typeof chunk === "string" ? chunk : String(chunk ?? "");
            if (piece.length >= full.length) {
              full = piece;
            } else {
              full += piece;
            }
            onChunk(full);
          }
        } catch (e) {
          if (!controller?.signal.aborted) throw e;
        } finally {
          controller = null;
        }
        return full;
      },
      cancel() { controller?.abort(); },
      destroy() {
        controller?.abort();
        session.destroy();
      },
    };
  } finally {
    pendingCreationCancel = null;
  }
}

// ── WebLLM ────────────────────────────────────────────────────────────────────

let webllmEngine: MLCEngineInterface | null = null;
let loadedModelId: string | null = null;

async function tryWebLLM(
  systemPrompt: string,
  modelId: string,
  workerURL: string,
  onProgress?: (msg: string) => void,
): Promise<LLMSession | null> {
  try {
    // Reload if model changed
    if (webllmEngine && loadedModelId !== modelId) {
      webllmEngine = null;
      loadedModelId = null;
    }

    if (!webllmEngine) {
      const rec = MODELS.find(m => m.id === modelId);
      onProgress?.(`Loading ${rec?.label ?? modelId}…`);
      const worker = new Worker(workerURL, { type: "module" });
      let rejectCancel: (() => void) | null = null;
      const cancelPromise = new Promise<never>((_, reject) => {
        rejectCancel = () => reject(new LLMCanceledError());
      });
      cancelPromise.catch(() => {});
      pendingCreationCancel = () => {
        worker.terminate();
        webllmEngine = null;
        loadedModelId = null;
        rejectCancel!();
      };
      let engine: MLCEngineInterface;
      try {
        const createPromise = CreateWebWorkerMLCEngine(
          worker,
          modelId,
          {
            initProgressCallback: (p) => {
              const pct = Math.round((p.progress ?? 0) * 100);
              onProgress?.(`Loading model: ${pct}% — ${p.text ?? ""}`);
            },
          },
        );
        createPromise.catch(() => {});
        engine = await Promise.race([createPromise, cancelPromise]);
      } finally {
        pendingCreationCancel = null;
      }
      webllmEngine = engine;
      loadedModelId = modelId;
    }

    const sysPrompt = systemPrompt;
    const maxHistoryMessages = 12;
    const history: { role: "user" | "assistant"; content: string }[] = [];
    const trim = () => {
      while (history.length > maxHistoryMessages) history.shift();
    };
    let cancelled = false;
    return {
      async prompt(text, onChunk) {
        cancelled = false;
        history.push({ role: "user", content: text });
        trim();
        let full = "";
        let aborted = false;
        try {
          const stream = await webllmEngine!.chat.completions.create({
            messages: [
              { role: "system", content: sysPrompt },
              ...history,
            ],
            stream: true,
            temperature: 0.7,
            max_tokens: 512,
          });
          for await (const chunk of stream) {
            if (cancelled) { aborted = true; break; }
            const token = chunk.choices[0]?.delta?.content ?? "";
            if (token) { full += token; onChunk(full); }
          }
        } catch (e) {
          if (!cancelled) {
            history.pop();
            throw e;
          }
          aborted = true;
        }
        if (aborted) {
          history.pop();
          return full;
        }
        history.push({ role: "assistant", content: full });
        trim();
        return full;
      },
      cancel() {
        cancelled = true;
        webllmEngine?.interruptGenerate();
      },
      destroy() { /* keep engine alive across chats */ },
    };
  } catch (e) {
    if (e instanceof LLMCanceledError) throw e;
    console.warn("WebLLM unavailable:", e);
    return null;
  }
}

// ── Public API ────────────────────────────────────────────────────────────────

export async function createSession(
  systemPrompt: string,
  modelId: string,
  workerURL: string,
  onProgress?: (msg: string) => void,
  /** Called once when WebLLM will download this model (not cached). Chrome path never triggers this. */
  onWebLLMDownload?: (info: { sizeMB: number; label: string }) => void,
): Promise<LLMSession> {
  onProgress?.("Checking for browser AI…");

  const windowAI = await tryChromePromptAPI(systemPrompt, onProgress);
  if (windowAI) {
    onProgress?.("Using Chrome built-in AI (Gemini Nano)");
    return windowAI;
  }

  onProgress?.("Chrome AI unavailable, loading WebLLM…");

  const cached = await getCachedModels();
  const haveCached = cached.some((c) => c.modelId === modelId);
  if (!haveCached) {
    const rec = MODELS.find((m) => m.id === modelId);
    onWebLLMDownload?.({
      sizeMB: rec?.sizeMB ?? 0,
      label: rec?.label ?? modelId,
    });
  }

  const webllm = await tryWebLLM(systemPrompt, modelId, workerURL, onProgress);
  if (webllm) return webllm;

  throw new Error(
    "No LLM available. Requires Chrome 127+ with #prompt-api-for-gemini-nano, " +
    "or a WebGPU-capable browser."
  );
}