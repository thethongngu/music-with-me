<script lang="ts">
	import { onMount } from 'svelte';
	import WelcomeModal from '$lib/components/WelcomeModal.svelte';
	import AddSong from '$lib/components/AddSong.svelte';
	import NowPlaying from '$lib/components/NowPlaying.svelte';
	import Queue from '$lib/components/Queue.svelte';
	import { initPlayer, connectSSE, tryResumePlayback, getListeners } from '$lib/player.svelte.js';
	import { isDark, toggleTheme } from '$lib/theme.svelte.js';

	const listeners = $derived(getListeners());
	const dark = $derived(isDark());

	let joined = $state(false);
	let esRef: EventSource | null = null;

	onMount(() => {
		esRef = connectSSE();
		return () => esRef?.close();
	});

	function handleJoin() {
		joined = true;
		initPlayer('yt-player');
		tryResumePlayback();
	}
</script>

{#if !joined}
	<WelcomeModal onjoin={handleJoin} />
{/if}

<button class="theme-toggle" title={dark ? 'Switch to light mode' : 'Switch to dark mode'} onclick={toggleTheme}>
	{#if dark}
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>
	{:else}
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>
	{/if}
</button>

<div class="container" class:behind-modal={!joined}>
	<header>
		<h1>Music With Me</h1>
		<p class="listeners"><span class="count">{listeners}</span> listening</p>
	</header>

	<main>
		<AddSong />
		<NowPlaying />
		<Queue />
	</main>
</div>

<style>
	.theme-toggle {
		position: fixed;
		top: 16px;
		right: 16px;
		z-index: 200;
		background: var(--bg-card);
		border: 1px solid var(--border);
		border-radius: 10px;
		color: var(--text-secondary);
		width: 38px;
		height: 38px;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: color 0.15s, border-color 0.15s, background 0.2s;
	}
	.theme-toggle:hover {
		color: var(--text);
		border-color: var(--text-tertiary);
	}
	.container {
		max-width: 520px;
		margin: 0 auto;
		padding: 32px 20px 64px;
	}
	.behind-modal {
		pointer-events: none;
		user-select: none;
	}
	header {
		text-align: center;
		margin-bottom: 32px;
	}
	h1 {
		font-size: 1.25rem;
		font-weight: 600;
		color: var(--text);
		letter-spacing: -0.01em;
	}
	.listeners {
		font-size: 0.9375rem;
		color: var(--text-secondary);
		margin-top: 8px;
		font-weight: 400;
	}
	.listeners .count {
		font-size: 1.75rem;
		font-weight: 600;
		color: var(--text);
		display: block;
		line-height: 1.2;
	}
	main {
		display: flex;
		flex-direction: column;
		gap: 20px;
	}
</style>
