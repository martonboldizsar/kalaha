<script lang="ts">
    const cards = [
        {
            href: "/play",
            title: "🎯 Play vs AI",
            body: "Challenge a minimax engine or any neural agent you have trained. Toggle live move analysis to see what the agent is thinking.",
        },
        {
            href: "/online",
            title: "🌐 Online 2-player",
            body: "Share a room code and play head-to-head in real time. The server is authoritative, so the rules are always enforced.",
        },
        {
            href: "/lab",
            title: "🧪 Agent Lab",
            body: "Train neural agents with self-play reinforcement learning, watch live performance curves, tune the architecture and hyperparameters, and save the best strategies.",
        },
    ];
</script>

<section class="hero panel">
    <h1>Kalaha — play, train, and analyse</h1>
    <p class="muted">
        An online Kalaha (Mancala) game with a Go backend and a neural-network
        research lab. Two players can play online, and you can train, watch, and
        tune AI agents to discover winning strategies.
    </p>
</section>

<div class="grid cards">
    {#each cards as c (c.href)}
        <a class="card panel" href={c.href}>
            <h2>{c.title}</h2>
            <p class="muted">{c.body}</p>
            <span class="go">Open →</span>
        </a>
    {/each}
</div>

<style>
    .hero {
        margin-bottom: 1.5rem;
    }
    .hero h1 {
        font-size: 2rem;
    }
    .cards {
        grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
    }
    .card {
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
        color: var(--text);
        transition:
            transform 0.12s,
            border-color 0.12s;
    }
    .card:hover {
        text-decoration: none;
        transform: translateY(-3px);
        border-color: var(--accent);
    }
    .go {
        margin-top: auto;
        color: var(--accent);
        font-weight: 600;
    }
</style>
