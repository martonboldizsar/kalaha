// Client-side Kalaha engine, mirroring the authoritative Go implementation in
// backend/internal/game. Used for responsive local play versus an AI; online
// PvP is validated server-side instead.

import type { GameState, Player } from './types';

export const PITS = 6;
export const BOARD_SIZE = 14;
export const STORE_0 = 6;
export const STORE_1 = 13;

export function newGame(seeds = 4): GameState {
    const board = new Array(BOARD_SIZE).fill(seeds);
    board[STORE_0] = 0;
    board[STORE_1] = 0;
    return { board, turn: 0, over: false, winner: null };
}

export function opponent(p: Player): Player {
    return p === 0 ? 1 : 0;
}

export function storeOf(p: Player): number {
    return p === 0 ? STORE_0 : STORE_1;
}

/** Board index for a player-relative pit (0..5). */
export function boardIndex(p: Player, pit: number): number {
    return p === 0 ? pit : PITS + 1 + pit;
}

function pitRange(p: Player): [number, number] {
    return p === 0 ? [0, PITS - 1] : [PITS + 1, 2 * PITS];
}

export function legalMoves(s: GameState): number[] {
    if (s.over) return [];
    const [start] = pitRange(s.turn);
    const moves: number[] = [];
    for (let pit = 0; pit < PITS; pit++) {
        if (s.board[start + pit] > 0) moves.push(pit);
    }
    return moves;
}

export interface MoveResult {
    state: GameState;
    extraTurn: boolean;
    captured: number;
}

function sideEmpty(board: number[], p: Player): boolean {
    const [start, end] = pitRange(p);
    for (let i = start; i <= end; i++) if (board[i] > 0) return false;
    return true;
}

/** Returns a new state after sowing the given pit. Throws on illegal moves. */
export function applyMove(s: GameState, pit: number): MoveResult {
    if (s.over) throw new Error('game is over');
    if (pit < 0 || pit >= PITS) throw new Error('invalid pit');

    const board = s.board.slice();
    const mover = s.turn;
    const idx = boardIndex(mover, pit);
    let seeds = board[idx];
    if (seeds === 0) throw new Error('empty pit');

    const oppStore = storeOf(opponent(mover));
    const myStore = storeOf(mover);

    board[idx] = 0;
    let pos = idx;
    while (seeds > 0) {
        pos = (pos + 1) % BOARD_SIZE;
        if (pos === oppStore) continue;
        board[pos]++;
        seeds--;
    }

    let extraTurn = false;
    let captured = 0;
    const [myStart, myEnd] = pitRange(mover);
    const ownPit = pos >= myStart && pos <= myEnd;

    if (pos === myStore) {
        extraTurn = true;
    } else if (ownPit && board[pos] === 1) {
        const opp = 2 * PITS - pos;
        if (board[opp] > 0) {
            captured = board[opp] + 1;
            board[opp] = 0;
            board[pos] = 0;
            board[myStore] += captured;
        }
    }

    let turn: Player = extraTurn ? mover : opponent(mover);
    let over = false;
    let winner: Player | null = null;

    if (sideEmpty(board, 0) || sideEmpty(board, 1)) {
        for (const p of [0, 1] as Player[]) {
            const [start, end] = pitRange(p);
            const st = storeOf(p);
            for (let i = start; i <= end; i++) {
                board[st] += board[i];
                board[i] = 0;
            }
        }
        over = true;
        if (board[STORE_0] > board[STORE_1]) winner = 0;
        else if (board[STORE_1] > board[STORE_0]) winner = 1;
        else winner = null;
    }

    return { state: { board, turn, over, winner }, extraTurn, captured };
}

/** A single step of a sow animation: the board after the step and the index of
 *  the pit/store that was just touched (for highlighting). */
export interface MoveFrame {
    board: number[];
    last: number;
}

/**
 * Replays a move one seed at a time, returning the intermediate board frames
 * plus the authoritative end state. Used by the UI to animate sowing so moves
 * are easy to follow. The board is validated via applyMove first.
 */
export function moveFrames(s: GameState, pit: number): { frames: MoveFrame[]; result: MoveResult } {
    const result = applyMove(s, pit); // validates and yields the final state

    const frames: MoveFrame[] = [];
    const board = s.board.slice();
    const mover = s.turn;
    const idx = boardIndex(mover, pit);
    let seeds = board[idx];
    const oppStore = storeOf(opponent(mover));
    const myStore = storeOf(mover);

    // Lift the seeds out of the chosen pit.
    board[idx] = 0;
    frames.push({ board: board.slice(), last: idx });

    // Drop one seed per step.
    let pos = idx;
    while (seeds > 0) {
        pos = (pos + 1) % BOARD_SIZE;
        if (pos === oppStore) continue;
        board[pos]++;
        seeds--;
        frames.push({ board: board.slice(), last: pos });
    }

    // Capture animation: sweep the captured seeds into the mover's store.
    const [myStart, myEnd] = pitRange(mover);
    const ownPit = pos >= myStart && pos <= myEnd;
    if (pos !== myStore && ownPit && board[pos] === 1) {
        const opp = 2 * PITS - pos;
        if (board[opp] > 0) {
            const captured = board[opp] + 1;
            board[opp] = 0;
            board[pos] = 0;
            board[myStore] += captured;
            frames.push({ board: board.slice(), last: myStore });
        }
    }

    return { frames, result };
}

export function score(s: GameState): [number, number] {
    return [s.board[STORE_0], s.board[STORE_1]];
}
