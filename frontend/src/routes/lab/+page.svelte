<script lang="ts">
    import Chart from "$lib/Chart.svelte";
    import { api, streamTraining } from "$lib/api";
    import type { Agent, Hyperparams, Metric, TrainingRun } from "$lib/types";

    const defaults: Hyperparams = {
        hidden: [64, 32],
        activation: "relu",
        learningRate: 0.05,
        gamma: 0.98,
        temperature: 1.0,
        episodes: 3000,
        batchSize: 16,
        evalEvery: 150,
        evalGames: 100,
        maxPlies: 300,
        seed: 1,
    };

    let hp = $state<Hyperparams>({ ...defaults });
    let hiddenText = $state("64, 32");
    let runName = $state("");
    let runs = $state<TrainingRun[]>([]);
    let agents = $state<Agent[]>([]);
    let activeId = $state<string | null>(null);
    let metrics = $state<Metric[]>([]);
    let runStatus = $state<string>("");
    let busy = $state(false);
    let error = $state("");
    let stopStream: (() => void) | null = null;

    $effect(() => {
        refreshLists();
        return () => stopStream?.();
    });

    async function refreshLists() {
        try {
            [runs, agents] = await Promise.all([
                api.listRuns(),
                api.listAgents(),
            ]);
        } catch (e) {
            error = e instanceof Error ? e.message : "failed to load";
        }
    }

    function parseHidden(): number[] {
        return hiddenText
            .split(",")
            .map((s) => parseInt(s.trim(), 10))
            .filter((n) => Number.isFinite(n) && n > 0);
    }

    async function start() {
        error = "";
        busy = true;
        stopStream?.();
        metrics = [];
        try {
            const payload: Hyperparams = { ...hp, hidden: parseHidden() };
            const run = await api.startTraining(runName || "", payload);
            activeId = run.id;
            runStatus = "running";
            await refreshLists();
            follow(run.id);
        } catch (e) {
            error = e instanceof Error ? e.message : "failed to start";
        } finally {
            busy = false;
        }
    }

    function follow(id: string) {
        stopStream?.();
        activeId = id;
        metrics = [];
        runStatus = "running";
        stopStream = streamTraining(id, {
            onMetric: (m) => (metrics = [...metrics, m]),
            onDone: (status) => {
                runStatus = status;
                refreshLists();
            },
            onError: () => (runStatus = "stream error"),
        });
    }

    async function openRun(run: TrainingRun) {
        runName = run.name;
        hp = { ...run.hyperparams };
        hiddenText = run.hyperparams.hidden.join(", ");
        if (run.status === "running") {
            follow(run.id);
        } else {
            stopStream?.();
            activeId = run.id;
            runStatus = run.status;
            metrics = run.metrics ?? [];
        }
    }

    async function cancel() {
        if (!activeId) return;
        await api.cancelTraining(activeId).catch(() => {});
    }

    async function save() {
        if (!activeId) return;
        try {
            await api.saveAgent(activeId, runName || "agent");
            await refreshLists();
        } catch (e) {
            error = e instanceof Error ? e.message : "save failed";
        }
    }

    async function removeAgent(id: string) {
        await api.deleteAgent(id).catch(() => {});
        await refreshLists();
    }

    const last = $derived(metrics.length ? metrics[metrics.length - 1] : null);

    const winSeries = $derived([
        {
            label: "vs Random",
            color: "#7ee787",
            points: metrics.map((m) => ({ x: m.episode, y: m.winRateRandom })),
        },
        {
            label: "vs Minimax",
            color: "#f0883e",
            points: metrics.map((m) => ({ x: m.episode, y: m.winRateMinimax })),
        },
    ]);
    const lossSeries = $derived([
        {
            label: "Loss",
            color: "#6ea8fe",
            points: metrics.map((m) => ({ x: m.episode, y: m.loss })),
        },
    ]);
    const entropySeries = $derived([
        {
            label: "Policy entropy",
            color: "#d2a8ff",
            points: metrics.map((m) => ({ x: m.episode, y: m.entropy })),
        },
    ]);
    const lenSeries = $derived([
        {
            label: "Avg game length",
            color: "#f6c177",
            points: metrics.map((m) => ({ x: m.episode, y: m.avgGameLength })),
        },
    ]);
</script>

<h1>Agent Lab</h1>
<p class="muted">
    Train neural-network agents with self-play reinforcement learning. Tune the
    architecture and hyperparameters, watch performance evolve live, then save
    the strongest strategies to play against.
</p>

{#if error}<p class="error">{error}</p>{/if}

<div class="layout">
    <section class="panel tuner">
        <h2>Configuration</h2>
        <label>
            Run name
            <input bind:value={runName} placeholder="experiment-1" />
        </label>
        <label>
            Hidden layers (comma-separated)
            <input bind:value={hiddenText} placeholder="64, 32" />
        </label>
        <label>
            Activation
            <select bind:value={hp.activation}>
                <option value="relu">ReLU</option>
                <option value="tanh">Tanh</option>
            </select>
        </label>
        <div class="grid2">
            <label
                >Learning rate<input
                    type="number"
                    step="0.001"
                    bind:value={hp.learningRate}
                /></label
            >
            <label
                >Discount γ<input
                    type="number"
                    step="0.01"
                    bind:value={hp.gamma}
                /></label
            >
            <label
                >Temperature<input
                    type="number"
                    step="0.1"
                    bind:value={hp.temperature}
                /></label
            >
            <label
                >Episodes<input
                    type="number"
                    step="100"
                    bind:value={hp.episodes}
                /></label
            >
            <label
                >Batch size<input
                    type="number"
                    step="1"
                    bind:value={hp.batchSize}
                /></label
            >
            <label
                >Eval every<input
                    type="number"
                    step="50"
                    bind:value={hp.evalEvery}
                /></label
            >
            <label
                >Eval games<input
                    type="number"
                    step="10"
                    bind:value={hp.evalGames}
                /></label
            >
            <label
                >Seed<input
                    type="number"
                    step="1"
                    bind:value={hp.seed}
                /></label
            >
        </div>
        <div class="row actions">
            <button class="primary" onclick={start} disabled={busy}
                >Start training</button
            >
            <button onclick={cancel} disabled={runStatus !== "running"}
                >Cancel</button
            >
            <button
                onclick={() => {
                    hp = { ...defaults };
                    hiddenText = "64, 32";
                }}>Reset</button
            >
        </div>
    </section>

    <section class="panel monitor">
        <div class="row monitor-head">
            <h2>Live performance</h2>
            <span class="status {runStatus}">{runStatus || "idle"}</span>
            {#if last}
                <button
                    class="primary"
                    onclick={save}
                    disabled={runStatus === "running"}>Save agent</button
                >
            {/if}
        </div>

        {#if last}
            <div class="kpis">
                <div class="kpi">
                    <span class="v"
                        >{Math.round(last.winRateRandom * 100)}%</span
                    ><span class="l">vs Random</span>
                </div>
                <div class="kpi">
                    <span class="v"
                        >{Math.round(last.winRateMinimax * 100)}%</span
                    ><span class="l">vs Minimax</span>
                </div>
                <div class="kpi">
                    <span class="v">{last.episode}</span><span class="l"
                        >episodes</span
                    >
                </div>
                <div class="kpi">
                    <span class="v">{last.entropy.toFixed(2)}</span><span
                        class="l">entropy</span
                    >
                </div>
            </div>
        {/if}

        {#if metrics.length}
            <div class="charts">
                <Chart
                    title="Win rate"
                    series={winSeries}
                    yMin={0}
                    yMax={1}
                    yFormat={(v) => `${Math.round(v * 100)}%`}
                />
                <Chart title="Loss" series={lossSeries} />
                <Chart title="Policy entropy" series={entropySeries} />
                <Chart title="Average game length" series={lenSeries} />
            </div>
        {:else}
            <p class="muted empty">Start a run to see live training curves.</p>
        {/if}
    </section>
</div>

<div class="layout">
    <section class="panel">
        <h2>Training runs</h2>
        {#if runs.length === 0}
            <p class="muted">No runs yet.</p>
        {:else}
            <ul class="list">
                {#each runs as r (r.id)}
                    <li>
                        <button
                            class="link"
                            onclick={() => openRun(r)}
                            class:active={r.id === activeId}
                        >
                            {r.name}
                        </button>
                        <span class="status {r.status}">{r.status}</span>
                    </li>
                {/each}
            </ul>
        {/if}
    </section>

    <section class="panel">
        <h2>Saved agents</h2>
        {#if agents.length === 0}
            <p class="muted">
                No saved agents yet. Train one and click “Save agent”.
            </p>
        {:else}
            <ul class="list">
                {#each agents as a (a.id)}
                    <li>
                        <span>{a.name}</span>
                        <span class="muted"
                            >{Math.round(a.winRateRandom * 100)}% / {Math.round(
                                a.winRateMinimax * 100,
                            )}%</span
                        >
                        <button
                            class="danger small"
                            onclick={() => removeAgent(a.id)}>Delete</button
                        >
                    </li>
                {/each}
            </ul>
            <p class="muted small">
                Win rate vs Random / vs Minimax. Use them as opponents on the
                Play page.
            </p>
        {/if}
    </section>
</div>

<style>
    .layout {
        display: grid;
        grid-template-columns: 360px 1fr;
        gap: 1rem;
        margin-top: 1rem;
        align-items: start;
    }
    @media (max-width: 880px) {
        .layout {
            grid-template-columns: 1fr;
        }
    }
    .tuner label {
        display: flex;
        flex-direction: column;
        gap: 0.3rem;
        font-size: 0.8rem;
        color: var(--muted);
        margin-bottom: 0.6rem;
    }
    .grid2 {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 0.6rem;
    }
    .actions {
        margin-top: 0.8rem;
    }
    .monitor-head {
        align-items: center;
        gap: 0.8rem;
    }
    .monitor-head h2 {
        margin: 0;
    }
    .status {
        text-transform: uppercase;
        font-size: 0.7rem;
        letter-spacing: 0.05em;
        padding: 0.2rem 0.5rem;
        border-radius: 6px;
        border: 1px solid var(--border);
        color: var(--muted);
    }
    .status.running {
        color: var(--accent-2);
        border-color: var(--accent-2);
    }
    .status.done {
        color: var(--accent);
        border-color: var(--accent);
    }
    .kpis {
        display: grid;
        grid-template-columns: repeat(4, 1fr);
        gap: 0.6rem;
        margin: 0.8rem 0;
    }
    .kpi {
        background: var(--panel-2);
        border: 1px solid var(--border);
        border-radius: 10px;
        padding: 0.6rem;
        display: flex;
        flex-direction: column;
    }
    .kpi .v {
        font-size: 1.4rem;
        font-weight: 800;
    }
    .kpi .l {
        font-size: 0.7rem;
        color: var(--muted);
    }
    .charts {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 1rem;
    }
    @media (max-width: 1100px) {
        .charts {
            grid-template-columns: 1fr;
        }
    }
    .empty {
        padding: 2rem 0;
        text-align: center;
    }
    .list {
        list-style: none;
        margin: 0;
        padding: 0;
        display: flex;
        flex-direction: column;
        gap: 0.4rem;
    }
    .list li {
        display: flex;
        align-items: center;
        gap: 0.6rem;
        justify-content: space-between;
        padding: 0.4rem 0.5rem;
        border: 1px solid var(--border);
        border-radius: 8px;
    }
    .link {
        background: none;
        border: none;
        color: var(--accent);
        padding: 0;
    }
    .link.active {
        font-weight: 700;
    }
    button.small {
        padding: 0.25rem 0.5rem;
        font-size: 0.75rem;
    }
    .small {
        font-size: 0.8rem;
    }
    .error {
        color: var(--danger);
    }
</style>
