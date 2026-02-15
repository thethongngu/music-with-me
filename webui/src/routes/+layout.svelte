<script lang="ts">
	import { onMount } from 'svelte';
	import favicon from '$lib/assets/favicon.svg';
	import { applyTheme } from '$lib/theme.svelte.js';

	let { children } = $props();

	onMount(() => applyTheme());
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<link rel="preconnect" href="https://fonts.googleapis.com" />
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous" />
	<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600&display=swap" rel="stylesheet" />
	<title>Music With Me</title>
</svelte:head>

{@render children()}

<style>
	:global(*) {
		margin: 0;
		padding: 0;
		box-sizing: border-box;
	}

	/* Light theme (default) */
	:global(:root),
	:global([data-theme='light']) {
		--bg: #f5f5f7;
		--bg-card: #ffffff;
		--bg-card-hover: #f0f0f2;
		--border: #e2e2e7;
		--text: #1c1c1e;
		--text-secondary: #6e6e73;
		--text-tertiary: #aeaeb2;
		--accent: #6c6cf5;
		--accent-hover: #5a5ae0;
		--input-bg: #f0f0f2;
		--input-border: #d1d1d6;
		--progress-bg: #e2e2e7;
		--overlay-bg: rgba(245, 245, 247, 0.88);
		--volume-track: #d1d1d6;
	}

	/* Dark theme */
	:global([data-theme='dark']) {
		--bg: #0a0a0f;
		--bg-card: #13131f;
		--bg-card-hover: #1a1a2e;
		--border: #1e1e2e;
		--text: #ffffff;
		--text-secondary: #8a8a9a;
		--text-tertiary: #4a4a5a;
		--accent: #6c6cf5;
		--accent-hover: #5a5ae0;
		--input-bg: #13131f;
		--input-border: #1e1e2e;
		--progress-bg: #1e1e2e;
		--overlay-bg: rgba(5, 5, 10, 0.88);
		--volume-track: #1e1e2e;
	}

	:global(body) {
		font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
		background: var(--bg);
		color: var(--text-secondary);
		min-height: 100vh;
		-webkit-font-smoothing: antialiased;
		-moz-osx-font-smoothing: grayscale;
		transition: background 0.2s, color 0.2s;
	}
</style>
