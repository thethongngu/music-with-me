<script lang="ts">
	import { addToQueue } from '$lib/api.js';

	const COOLDOWN_MS = 2 * 60 * 1000;

	let url = $state('');
	let submitting = $state(false);
	let error = $state('');
	let inputEl: HTMLInputElement;
	let lastAddTime = 0;

	async function handleSubmit() {
		const trimmed = url.trim();
		if (!trimmed) return;

		const elapsed = Date.now() - lastAddTime;
		if (lastAddTime > 0 && elapsed < COOLDOWN_MS) {
			error = 'Too fast! Wait 2 minutes between songs.';
			return;
		}

		error = '';
		submitting = true;
		url = '';
		await addToQueue(trimmed);
		submitting = false;
		lastAddTime = Date.now();
		inputEl?.focus();
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter') handleSubmit();
	}
</script>

<div class="add-form">
	<input
		type="text"
		bind:this={inputEl}
		bind:value={url}
		onkeydown={handleKeydown}
		placeholder="Paste a YouTube link..."
	/>
	<button onclick={handleSubmit} disabled={submitting}>Add</button>
</div>
{#if error}
	<div class="error">{error}</div>
{/if}

<style>
	.add-form {
		display: flex;
		gap: 8px;
		margin-bottom: 32px;
	}
	.add-form input {
		flex: 1;
		padding: 10px 14px;
		border-radius: 8px;
		border: 1px solid #333;
		background: #1a1a1a;
		color: #fff;
		font-size: 14px;
		outline: none;
	}
	.add-form input:focus {
		border-color: #5b5bf7;
	}
	.add-form button {
		padding: 10px 20px;
		border-radius: 8px;
		border: none;
		background: #5b5bf7;
		color: #fff;
		font-size: 14px;
		cursor: pointer;
		white-space: nowrap;
	}
	.add-form button:hover {
		background: #4a4ae0;
	}
	.add-form button:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
	.error {
		color: #e04040;
		font-size: 13px;
		margin-top: -24px;
		margin-bottom: 24px;
	}
</style>
