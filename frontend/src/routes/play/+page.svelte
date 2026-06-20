<script lang="ts">
    import Board from "$lib/Board.svelte";
    import { api } from "$lib/api";
    import { applyMove, moveFrames, newGame, score } from "$lib/kalaha";
    import type { Agent, GameState, MoveAnalysis } from "$lib/types";

    let game = $state<GameState>(newGame());
    let agents = $state<Agent[]>([]);
    let opponent = $state<string>("minimax:6"); // "minimax:<depth>" or "agent:<id>"
    let thinking = $state(false);
    let animating = $state(false);
    let highlight = $state(-1);
    let showAnalysis = $state(true);
    let analysis = $state<Record<number, MoveAnalysis>>({});
    let message = $state("");

    // Pace of the sowing animation, in ms per seed.
    const STEP_MS = 260;
    const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

    const scores = $derived(score(game));
    const busy = $derived(thinking || animating);

    $effect(() => {
        api.listAgents()
            .then((a) => (agents = a))
            .catch(() => {});
    });

    // Refresh analysis whenever it's the human's turn and analysis is enabled.
    $effect(() => {
        if (
            !showAnalysis ||
            thinking ||
            animating ||
            game.over ||
            game.turn !== 0
        ) {
            analysis = {};
            return;
        }
        const snapshot = game.board.slice();
        const o = opponent; // track opponent so analysis refreshes on change
        const options = o.startsWith("agent:")
            ? { agentId: o.slice(6) }
            : { depth: Number(o.split(":")[1] ?? 6) };
        api.analyze(snapshot, 0, options)
            .then((res) => {
                const map: Record<number, MoveAnalysis> = {};
                for (const m of res.moves) map[m.pit] = m;
                analysis = map;
            })
            .catch(() => (analysis = {}));
    });

    function opts() {
        if (opponent.startsWith("agent:"))
            return { agentId: opponent.slice(6) };
        return { depth: Number(opponent.split(":")[1] ?? 6) };
    }

    // Replays a move one seed at a time, then snaps to the authoritative state.
    async function animateMove(
        from: GameState,
        pit: number,
        finalState: GameState,
    ) {
        const { frames } = moveFrames(from, pit);
        animating = true;
        analysis = {};
        for (const f of frames) {
            game = {
                board: f.board,
                turn: from.turn,
                over: false,
                winner: null,
            };
            highlight = f.last;
            await sleep(STEP_MS);
        }
        highlight = -1;
        game = finalState;
        animating = false;
    }

    async function humanPlay(pit: number) {
        if (busy || game.over || game.turn !== 0) return;
        message = "";
        const before = game;
        await animateMove(before, pit, applyMove(before, pit).state);
        await runAI();
    }

    async function runAI() {
        // AI keeps moving while it is its turn (handles extra-turn chains).
        while (!game.over && game.turn === 1) {
            thinking = true;
            try {
                await sleep(350);
                const before = game;
                const res = await api.aiMove(before.board.slice(), 1, opts());
                thinking = false;
                await animateMove(before, res.pit, res.state);
            } catch (e) {
                message = e instanceof Error ? e.message : "AI error";
                thinking = false;
                break;
            }
        }
        thinking = false;
    }

    function reset() {
        if (busy) return;
        game = newGame();
        analysis = {};
        highlight = -1;
        message = "";
    }

    const winnerText = $derived(
        !game.over
            ? ""
            : game.winner === null
              ? "It's a draw"
              : game.winner === 0
                ? "You won! \u{1F389}"
                : "You lost.",
    );
</script>

<h1>Play vs AI</h1>

<div class="row controls panel">
    <label>
        Opponent
        <select bind:value={opponent} disabled={thinking}>
            <optgroup label="Minimax search">
                <option value="minimax:2">Minimax · easy (d2)</option>
                <option value="minimax:6">Minimax · medium (d6)</option>
                <option value="minimax:9">Minimax · hard (d9)</option>
            </optgroup>
            {#if agents.length}
                <optgroup label="Trained agents">
                    {#each agents as a (a.id)}
                        <option value={`agent:${a.id}`}
                            >{a.name} · {Math.round(a.winRateRandom * 100)}% vs
                            random</option
                        >
                    {/each}
                </optgroup>
            {/if}
        </select>
    </label>
    <label class="check">
        <input type="checkbox" bind:checked={showAnalysis} />
        Show move analysis
    </label>
    <button onclick={reset} disabled={busy}>New game</button>
    <div class="status">
        <span class="badge p0">You {scores[0]}</span>
        <span class="badge p1">AI {scores[1]}</span>
        {#if thinking}<span class="muted">AI thinking…</span>{/if}
    </div>
</div>

{#if message}<p class="error">{message}</p>{/if}

<div class="boardwrap">
    <Board
        state={game}
        bottom={0}
        interactiveFor={busy ? null : 0}
        {analysis}
        {highlight}
        onplay={humanPlay}
    />
</div>

{#if game.over}
    <div class="panel result">
        <h2>{winnerText}</h2>
        <button class="primary" onclick={reset}>Play again</button>
    </div>
{/if}

<p class="muted legend">
    Green ring = the agent's most-likely move · percentages are the policy's
    probability · hover a pit for its search value.
</p>

<style>
    .controls {
        align-items: flex-end;
        margin-bottom: 1rem;
    }
    label {
        display: flex;
        flex-direction: column;
        gap: 0.3rem;
        font-size: 0.85rem;
        color: var(--muted);
    }
    label.check {
        flex-direction: row;
        align-items: center;
        gap: 0.4rem;
    }
    .status {
        margin-left: auto;
        display: flex;
        gap: 0.5rem;
        align-items: center;
    }
    .badge {
        padding: 0.3rem 0.6rem;
        border-radius: 8px;
        font-weight: 600;
        border: 1px solid var(--border);
    }
    .badge.p0 {
        color: var(--p0);
    }
    .badge.p1 {
        color: var(--p1);
    }
    .boardwrap {
        max-width: 760px;
    }
    .result {
        margin-top: 1rem;
        display: flex;
        align-items: center;
        justify-content: space-between;
    }
    .error {
        color: var(--danger);
    }
    .legend {
        margin-top: 1rem;
        font-size: 0.8rem;
    }
</style>
