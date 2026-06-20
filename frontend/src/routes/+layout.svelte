<script lang="ts">
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';
	import { page } from '$app/state';

	let { children } = $props();

	const links = [
		{ href: '/', label: 'Home' },
		{ href: '/play', label: 'Play vs AI' },
		{ href: '/online', label: 'Online' },
		{ href: '/lab', label: 'Agent Lab' }
	];
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<nav>
	<a class="brand" href="/">🪨 Kalaha</a>
	<div class="links">
		{#each links as l (l.href)}
			<a href={l.href} class:active={page.url.pathname === l.href}>{l.label}</a>
		{/each}
	</div>
</nav>

<main class="container">
	{@render children?.()}
</main>

<style>
	nav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0.9rem 1.5rem;
		border-bottom: 1px solid var(--border);
		background: rgba(15, 17, 23, 0.7);
		backdrop-filter: blur(8px);
		position: sticky;
		top: 0;
		z-index: 10;
	}
	.brand {
		font-weight: 800;
		font-size: 1.15rem;
		color: var(--text);
	}
	.brand:hover {
		text-decoration: none;
	}
	.links {
		display: flex;
		gap: 0.5rem;
	}
	.links a {
		padding: 0.4rem 0.8rem;
		border-radius: 8px;
		color: var(--muted);
	}
	.links a:hover {
		color: var(--text);
		text-decoration: none;
		background: var(--panel-2);
	}
	.links a.active {
		color: var(--text);
		background: var(--panel);
		border: 1px solid var(--border);
	}
</style>
