// Shared types mirroring the Go backend JSON contracts.

export type Player = 0 | 1;

export interface GameState {
    board: number[]; // 14 cells
    turn: Player;
    over: boolean;
    winner: Player | null;
}

export interface Hyperparams {
    hidden: number[];
    activation: 'relu' | 'tanh';
    learningRate: number;
    gamma: number;
    temperature: number;
    episodes: number;
    batchSize: number;
    evalEvery: number;
    evalGames: number;
    maxPlies: number;
    seed: number;
}

export interface Metric {
    episode: number;
    loss: number;
    avgReturn: number;
    entropy: number;
    avgGameLength: number;
    winRateRandom: number;
    winRateMinimax: number;
}

export interface TrainingRun {
    id: string;
    name: string;
    status: 'running' | 'done' | 'error' | 'cancelled';
    hyperparams: Hyperparams;
    metrics: Metric[] | null;
    error?: string;
    createdAt: string;
}

export interface Agent {
    id: string;
    name: string;
    hyperparams: Hyperparams;
    winRateRandom: number;
    winRateMinimax: number;
    episodes: number;
    createdAt: string;
}

export interface MoveAnalysis {
    pit: number;
    probability: number;
    value: number;
    extraTurn: boolean;
    captured: number;
}

export interface AIMoveResponse {
    pit: number;
    extraTurn: boolean;
    captured: number;
    state: GameState;
}
