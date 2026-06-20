// Typed client for the Kalaha backend REST API and training event stream.

import { env } from '$env/dynamic/public';
import type {
    Agent,
    AIMoveResponse,
    GameState,
    Hyperparams,
    Metric,
    MoveAnalysis,
    Player,
    TrainingRun
} from './types';

const BASE = env.PUBLIC_API_URL || 'http://localhost:8080';

async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await fetch(`${BASE}${path}`, {
        ...init,
        headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) }
    });
    if (!res.ok) {
        let message = `${res.status} ${res.statusText}`;
        try {
            const body = await res.json();
            if (body?.error) message = body.error;
        } catch {
            /* ignore */
        }
        throw new Error(message);
    }
    if (res.status === 204) return undefined as T;
    return res.json() as Promise<T>;
}

export const api = {
    health: () => request<{ status: string }>('/api/health'),

    aiMove: (board: number[], turn: Player, opts: { agentId?: string; depth?: number } = {}) =>
        request<AIMoveResponse>('/api/ai/move', {
            method: 'POST',
            body: JSON.stringify({ board, turn, agentId: opts.agentId, depth: opts.depth })
        }),

    analyze: (board: number[], turn: Player, opts: { agentId?: string; depth?: number } = {}) =>
        request<{ moves: MoveAnalysis[]; turn: Player; over?: boolean }>('/api/analyze', {
            method: 'POST',
            body: JSON.stringify({ board, turn, agentId: opts.agentId, depth: opts.depth })
        }),

    listAgents: () => request<Agent[]>('/api/agents'),
    getAgent: (id: string) => request<Agent>(`/api/agents/${id}`),
    deleteAgent: (id: string) => request<void>(`/api/agents/${id}`, { method: 'DELETE' }),

    trainingDefaults: () => request<Hyperparams>('/api/training/defaults'),
    listRuns: () => request<TrainingRun[]>('/api/training'),
    getRun: (id: string) => request<TrainingRun>(`/api/training/${id}`),
    startTraining: (name: string, hyperparams: Hyperparams) =>
        request<TrainingRun>('/api/training', {
            method: 'POST',
            body: JSON.stringify({ name, hyperparams })
        }),
    cancelTraining: (id: string) =>
        request<{ status: string }>(`/api/training/${id}/cancel`, { method: 'POST' }),
    saveAgent: (id: string, name: string) =>
        request<Agent>(`/api/training/${id}/save`, {
            method: 'POST',
            body: JSON.stringify({ name })
        })
};

/**
 * Subscribes to a training run's live metric stream via Server-Sent Events.
 * Returns a function that closes the stream.
 */
export function streamTraining(
    id: string,
    handlers: { onMetric?: (m: Metric) => void; onDone?: (status: string) => void; onError?: () => void }
): () => void {
    const url = `${BASE}/api/training/${id}/stream`;
    const es = new EventSource(url);
    es.addEventListener('metric', (e) => handlers.onMetric?.(JSON.parse((e as MessageEvent).data)));
    es.addEventListener('done', (e) => {
        handlers.onDone?.(JSON.parse((e as MessageEvent).data).status);
        es.close();
    });
    es.onerror = () => {
        handlers.onError?.();
        es.close();
    };
    return () => es.close();
}

export const apiBase = BASE;
