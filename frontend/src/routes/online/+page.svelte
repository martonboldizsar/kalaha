<script lang="ts">
    import { env } from "$env/dynamic/public";
    import Board from "$lib/Board.svelte";
    import { moveFrames, newGame, score } from "$lib/kalaha";
    import type { GameState, Player } from "$lib/types";

    const WS_BASE = env.PUBLIC_WS_URL || "ws://localhost:8080";

    let room = $state("");
    let nick = $state("");
    let connected = $state(false);
    let seat = $state<Player | null>(null);
    let players = $state(0);
    let names = $state<string[]>(["", ""]);
    let status = $state("Enter a room code to start.");
    let game = $state<GameState>(newGame());
    let animating = $state(false);
    let highlight = $state(-1);
    let socket: WebSocket | null = null;

    // Pace of the sowing animation, in ms per seed.
    const STEP_MS = 260;
    const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
    // Serializes animations so overlapping messages play back in order.
    let queue: Promise<void> = Promise.resolve();

    const scores = $derived(score(game));
    const myTurn = $derived(
        seat !== null &&
            game.turn === seat &&
            !game.over &&
            players === 2 &&
            !animating,
    );

    function randomCode() {
        room = Math.random().toString(36).slice(2, 7).toUpperCase();
    }

    // Replays the opponent's (or our own) move one seed at a time, then snaps to
    // the authoritative server state.
    async function applyState(next: GameState, pit: number | undefined) {
        if (typeof pit === "number" && pit >= 0 && !game.over) {
            try {
                const from = game;
                const { frames } = moveFrames(from, pit);
                animating = true;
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
            } catch {
                // Board desync — skip the animation and just show the state.
            } finally {
                highlight = -1;
                animating = false;
            }
        }
        game = next;
    }

    function connect() {
        if (!room) return;
        disconnect();
        const params = new URLSearchParams({ room });
        if (nick.trim()) params.set("name", nick.trim());
        const url = `${WS_BASE}/ws/play?${params.toString()}`;
        socket = new WebSocket(url);
        status = "Connecting…";

        socket.onopen = () => {
            connected = true;
            status = "Waiting for the second player…";
        };
        socket.onmessage = (ev) => {
            const msg = JSON.parse(ev.data);
            if (Array.isArray(msg.names)) names = msg.names;
            switch (msg.type) {
                case "joined":
                    seat = msg.seat;
                    players = msg.players;
                    break;
                case "state": {
                    if (typeof msg.players === "number") players = msg.players;
                    status = players < 2 ? "Waiting for opponent…" : "Game on!";
                    const next = msg.state as GameState;
                    const pit = msg.pit as number | undefined;
                    queue = queue.then(() => applyState(next, pit));
                    break;
                }
                case "opponent_left":
                    players = 1;
                    status = "Opponent left the room.";
                    break;
                case "error":
                    status = `Error: ${msg.message}`;
                    break;
            }
        };
        socket.onclose = () => {
            connected = false;
            status = "Disconnected.";
        };
        socket.onerror = () => {
            status = "Connection error.";
        };
    }

    function disconnect() {
        socket?.close();
        socket = null;
        connected = false;
        seat = null;
        players = 0;
        names = ["", ""];
        animating = false;
        highlight = -1;
    }

    function play(pit: number) {
        if (!myTurn || !socket) return;
        socket.send(JSON.stringify({ type: "move", pit }));
    }

    $effect(() => () => disconnect());

    const nameOf = (p: Player) => names[p] || `P${p}`;
    const winnerText = $derived(
        !game.over
            ? ""
            : game.winner === null
              ? "It's a draw"
              : `${nameOf(game.winner)} won!${seat === game.winner ? " 🎉" : ""}`,
    );
</script>

<h1>Online 2-player</h1>

<div class="row controls panel">
    <label>
        Nickname
        <input
            bind:value={nick}
            placeholder="Your name"
            maxlength="20"
            disabled={connected}
        />
    </label>
    <label>
        Room code
        <div class="row tight">
            <input
                bind:value={room}
                placeholder="e.g. AB3XY"
                maxlength="12"
                disabled={connected}
            />
            <button onclick={randomCode} disabled={connected}>Random</button>
        </div>
    </label>
    {#if !connected}
        <button class="primary" onclick={connect} disabled={!room}
            >Join room</button
        >
    {:else}
        <button class="danger" onclick={disconnect}>Leave</button>
    {/if}
    <div class="status">
        {#if seat !== null}<span class="badge">You are {nameOf(seat)}</span
            >{/if}
        <span class="badge p0">{nameOf(0)} {scores[0]}</span>
        <span class="badge p1">{nameOf(1)} {scores[1]}</span>
    </div>
</div>

<p class="muted">{status}</p>

<div class="boardwrap">
    <Board
        state={game}
        bottom={seat ?? 0}
        interactiveFor={myTurn ? seat : null}
        {highlight}
        onplay={play}
    />
</div>

{#if game.over && players === 2}
    <div class="panel result">
        <h2>{winnerText}</h2>
    </div>
{/if}

<p class="muted legend">
    Share the room code with a friend. The first to join is P0 and moves first.
    The server enforces all moves.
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
    .row.tight {
        gap: 0.5rem;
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
    }
    .legend {
        margin-top: 1rem;
        font-size: 0.8rem;
    }
</style>
