<script lang="ts">
    import { boardIndex, storeOf } from "$lib/kalaha";
    import type { GameState, Player, MoveAnalysis } from "$lib/types";

    interface Props {
        state: GameState;
        /** Which player's pits are drawn along the bottom row. */
        bottom?: Player;
        /** Player whose pits are clickable right now, or null for read-only. */
        interactiveFor?: Player | null;
        /** Optional per-pit analysis (keyed by bottom-player pit 0..5). */
        analysis?: Record<number, MoveAnalysis>;
        /** Board index currently being sown into, for an animation pulse. */
        highlight?: number;
        onplay?: (pit: number) => void;
    }

    let {
        state,
        bottom = 0,
        interactiveFor = null,
        analysis = {},
        highlight = -1,
        onplay,
    }: Props = $props();

    const top = $derived((bottom === 0 ? 1 : 0) as Player);

    // Bottom row: bottom player's pits 0..5 left-to-right.
    const bottomPits = $derived(
        Array.from({ length: 6 }, (_, pit) => ({
            pit,
            idx: boardIndex(bottom, pit),
        })),
    );
    // Top row: opponent pits 5..0 so they sit visually opposite.
    const topPits = $derived(
        Array.from({ length: 6 }, (_, k) => {
            const pit = 5 - k;
            return { pit, idx: boardIndex(top, pit) };
        }),
    );

    const clickable = $derived(
        interactiveFor === bottom && !state.over && state.turn === bottom,
    );

    // Highest-probability pit in the supplied analysis, for highlighting.
    const bestPit = $derived.by(() => {
        let best = -1;
        let bestP = -Infinity;
        for (const [pit, a] of Object.entries(analysis)) {
            if ((a.probability ?? 0) > bestP) {
                bestP = a.probability ?? 0;
                best = Number(pit);
            }
        }
        return bestP > 0 ? best : -1;
    });

    function play(pit: number, seeds: number) {
        if (!clickable || seeds === 0) return;
        onplay?.(pit);
    }

    function dots(n: number): number {
        return Math.min(n, 18);
    }
</script>

<div class="board">
    <div
        class="store store-top"
        class:active={state.turn === top}
        class:lit={highlight === storeOf(top)}
    >
        <span class="store-count">{state.board[storeOf(top)]}</span>
        <span class="store-label">P{top}</span>
    </div>

    <div class="pits">
        <div class="pit-row">
            {#each topPits as { idx } (idx)}
                <div
                    class="pit opp"
                    class:turn={state.turn === top}
                    class:lit={highlight === idx}
                >
                    <span class="count">{state.board[idx]}</span>
                    <div class="seeds">
                        {#each Array(dots(state.board[idx])) as _, i (i)}
                            <span class="seed"></span>
                        {/each}
                    </div>
                </div>
            {/each}
        </div>
        <div class="pit-row">
            {#each bottomPits as { pit, idx } (idx)}
                <button
                    class="pit mine"
                    class:clickable={clickable && state.board[idx] > 0}
                    class:best={analysis[pit] && pit === bestPit}
                    class:lit={highlight === idx}
                    disabled={!clickable || state.board[idx] === 0}
                    onclick={() => play(pit, state.board[idx])}
                    title={analysis[pit]
                        ? `value ${analysis[pit].value.toFixed(1)}${analysis[pit].extraTurn ? " · extra turn" : ""}${analysis[pit].captured ? ` · captures ${analysis[pit].captured}` : ""}`
                        : ""}
                >
                    <span class="count">{state.board[idx]}</span>
                    <div class="seeds">
                        {#each Array(dots(state.board[idx])) as _, i (i)}
                            <span class="seed"></span>
                        {/each}
                    </div>
                    {#if analysis[pit]}
                        <span class="prob"
                            >{Math.round(
                                (analysis[pit].probability ?? 0) * 100,
                            )}%</span
                        >
                    {/if}
                </button>
            {/each}
        </div>
    </div>

    <div
        class="store store-bottom"
        class:active={state.turn === bottom}
        class:lit={highlight === storeOf(bottom)}
    >
        <span class="store-count">{state.board[storeOf(bottom)]}</span>
        <span class="store-label">P{bottom}</span>
    </div>
</div>

<style>
    .board {
        display: grid;
        grid-template-columns: auto 1fr auto;
        gap: 1rem;
        align-items: stretch;
        background: linear-gradient(160deg, #20242f, #161922);
        border: 1px solid var(--border);
        border-radius: 20px;
        padding: 1.25rem;
        box-shadow: inset 0 0 40px rgba(0, 0, 0, 0.35);
    }
    .pits {
        display: grid;
        gap: 0.9rem;
    }
    .pit-row {
        display: grid;
        grid-template-columns: repeat(6, 1fr);
        gap: 0.9rem;
    }
    .pit {
        position: relative;
        aspect-ratio: 1;
        min-width: 64px;
        border-radius: 50%;
        background: radial-gradient(circle at 35% 30%, #2c3242, #11141c);
        border: 1px solid var(--border);
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        color: var(--text);
        padding: 0;
    }
    .pit.opp {
        border-color: color-mix(in srgb, var(--p1) 35%, var(--border));
    }
    .pit.mine {
        border-color: color-mix(in srgb, var(--p0) 35%, var(--border));
    }
    .pit.clickable {
        cursor: pointer;
        box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 60%, transparent);
    }
    .pit.clickable:hover {
        transform: translateY(-2px);
    }
    .pit.best {
        box-shadow: 0 0 0 2px var(--accent-2);
    }
    .pit.lit {
        animation: pop 0.32s ease;
        border-color: var(--accent);
        box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 55%, transparent);
    }
    @keyframes pop {
        0% {
            transform: scale(1);
        }
        45% {
            transform: scale(1.12);
        }
        100% {
            transform: scale(1);
        }
    }
    .count {
        font-size: 1.4rem;
        font-weight: 700;
        z-index: 2;
        transition: transform 0.15s ease;
    }
    .pit.lit .count,
    .store.lit .store-count {
        transform: scale(1.25);
    }
    .seeds {
        position: absolute;
        inset: 14%;
        display: flex;
        flex-wrap: wrap;
        gap: 2px;
        align-content: center;
        justify-content: center;
        opacity: 0.5;
        pointer-events: none;
    }
    .seed {
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background: var(--seed);
    }
    .prob {
        position: absolute;
        bottom: -1.1rem;
        font-size: 0.7rem;
        color: var(--accent);
    }
    .store {
        min-width: 80px;
        border-radius: 40px;
        background: radial-gradient(circle at 50% 20%, #2c3242, #11141c);
        border: 1px solid var(--border);
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 0.25rem;
    }
    .store.active {
        border-color: var(--accent);
        box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 40%, transparent);
    }
    .store.lit {
        animation: pop 0.32s ease;
        border-color: var(--accent);
        box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 55%, transparent);
    }
    .store-count {
        font-size: 2rem;
        font-weight: 800;
        transition: transform 0.15s ease;
    }
    .store-label {
        font-size: 0.75rem;
        color: var(--muted);
    }
</style>
