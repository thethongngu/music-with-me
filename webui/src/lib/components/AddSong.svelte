<script lang="ts">
	import { addToQueue } from '$lib/api.js';

	const WINDOW_MS = 5 * 60 * 1000;
	const MAX_SONGS = 5;

	let url = $state('');
	let submitting = $state(false);
	let error = $state('');
	let inputEl: HTMLInputElement;
	let addTimes: number[] = [];

	async function handleSubmit() {
		const trimmed = url.trim();
		if (!trimmed) return;

		const now = Date.now();
		addTimes = addTimes.filter((t) => now - t < WINDOW_MS);
		if (addTimes.length >= MAX_SONGS) {
			const oldestAge = now - addTimes[0];
			const waitSec = Math.ceil((WINDOW_MS - oldestAge) / 1000);
			const mins = Math.floor(waitSec / 60);
			const secs = waitSec % 60;
			error = `Limit reached! Wait ${mins}m ${secs}s before adding another song.`;
			return;
		}

		error = '';
		submitting = true;
		url = '';
		await addToQueue(trimmed);
		submitting = false;
		addTimes.push(Date.now());
		inputEl?.focus();
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter') handleSubmit();
	}
</script>

<div class="add-song">
	<div class="input-row">
		<input
			type="text"
			bind:this={inputEl}
			bind:value={url}
			onkeydown={handleKeydown}
			placeholder="Paste a YouTube link..."
		/>
		<button onclick={handleSubmit} disabled={submitting}>
			{#if submitting}
				<span class="spinner"></span>
			{:else}
				Add
			{/if}
		</button>
	</div>
	{#if error}
		<p class="error">{error}</p>
	{/if}
</div>

<style>
	.add-song {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.input-row {
		display: flex;
		gap: 8px;
	}
	input {
		flex: 1;
		padding: 10px 14px;
		border-radius: 10px;
		border: 1px solid var(--input-border);
		background: var(--input-bg);
		color: var(--text);
		font-size: 0.8125rem;
		font-family: inherit;
		outline: none;
		transition: border-color 0.15s, background 0.2s;
	}
	input::placeholder {
		color: var(--text-tertiary);
	}
	input:focus {
		border-color: var(--accent);
	}
	button {
		padding: 10px 20px;
		border-radius: 10px;
		border: none;
		background: var(--accent);
		color: #fff;
		font-size: 0.8125rem;
		font-weight: 500;
		font-family: inherit;
		cursor: pointer;
		white-space: nowrap;
		transition: background 0.15s;
		min-width: 64px;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	button:hover {
		background: var(--accent-hover);
	}
	button:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
	.spinner {
		width: 14px;
		height: 14px;
		border: 2px solid rgba(255,255,255,0.3);
		border-top-color: #fff;
		border-radius: 50%;
		animation: spin 0.6s linear infinite;
	}
	@keyframes spin {
		to { transform: rotate(360deg); }
	}
	.error {
		color: #ef4444;
		font-size: 0.75rem;
	}
</style>
