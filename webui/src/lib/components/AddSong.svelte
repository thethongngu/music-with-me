<script lang="ts">
	import { addToQueue, searchYouTube } from '$lib/api.js';
	import type { SearchResult } from '$lib/types.js';

	const WINDOW_MS = 5 * 60 * 1000;
	const MAX_SONGS = 5;
	const DEBOUNCE_MS = 400;

	let url = $state('');
	let submitting = $state(false);
	let error = $state('');
	let inputEl: HTMLInputElement;
	let addTimes: number[] = [];

	let searchResults = $state<SearchResult[]>([]);
	let showDropdown = $state(false);
	let searching = $state(false);
	let debounceTimer: ReturnType<typeof setTimeout> | undefined;
	let selectedIndex = $state(-1);

	function isUrl(text: string): boolean {
		return text.trimStart().startsWith('http');
	}

	function handleInput() {
		const trimmed = url.trim();
		if (!trimmed || isUrl(trimmed)) {
			searchResults = [];
			showDropdown = false;
			clearTimeout(debounceTimer);
			return;
		}

		clearTimeout(debounceTimer);
		debounceTimer = setTimeout(async () => {
			searching = true;
			searchResults = await searchYouTube(trimmed);
			selectedIndex = -1;
			showDropdown = searchResults.length > 0;
			searching = false;
		}, DEBOUNCE_MS);
	}

	async function selectResult(result: SearchResult) {
		showDropdown = false;
		searchResults = [];
		const ytUrl = `https://www.youtube.com/watch?v=${result.videoId}`;
		url = '';
		await submitUrl(ytUrl);
	}

	function dismissDropdown() {
		// Small delay so click on result fires before dismiss
		setTimeout(() => {
			showDropdown = false;
		}, 200);
	}

	async function submitUrl(value: string) {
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
		await addToQueue(value);
		submitting = false;
		addTimes.push(Date.now());
		inputEl?.focus();
	}

	async function handleSubmit() {
		const trimmed = url.trim();
		if (!trimmed) return;
		showDropdown = false;
		searchResults = [];
		clearTimeout(debounceTimer);
		url = '';
		await submitUrl(trimmed);
	}

	function handleKeydown(e: KeyboardEvent) {
		if (showDropdown && searchResults.length > 0) {
			if (e.key === 'ArrowDown') {
				e.preventDefault();
				selectedIndex = (selectedIndex + 1) % searchResults.length;
				return;
			}
			if (e.key === 'ArrowUp') {
				e.preventDefault();
				selectedIndex = selectedIndex <= 0 ? searchResults.length - 1 : selectedIndex - 1;
				return;
			}
			if (e.key === 'Enter') {
				e.preventDefault();
				if (selectedIndex >= 0) {
					selectResult(searchResults[selectedIndex]);
				}
				return;
			}
		}
		if (e.key === 'Enter') handleSubmit();
		if (e.key === 'Escape') {
			showDropdown = false;
			selectedIndex = -1;
		}
	}
</script>

<div class="add-song">
	<div class="input-row">
		<div class="input-wrapper">
			<input
				type="text"
				bind:this={inputEl}
				bind:value={url}
				oninput={handleInput}
				onkeydown={handleKeydown}
				onblur={dismissDropdown}
				placeholder="Paste a YouTube link or search for a song..."
			/>
			{#if showDropdown}
				<ul class="dropdown">
					{#each searchResults as result, i}
						<li>
							<button class="result-btn" class:selected={i === selectedIndex} onmousedown={() => selectResult(result)}>
								<img src={result.thumbnail} alt="" class="thumb" />
								<span class="result-title">{result.title}</span>
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
		<button class="add-btn" onclick={handleSubmit} disabled={submitting}>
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
	.input-wrapper {
		flex: 1;
		position: relative;
	}
	input {
		width: 100%;
		padding: 10px 14px;
		border-radius: 10px;
		border: 1px solid var(--input-border);
		background: var(--input-bg);
		color: var(--text);
		font-size: 0.8125rem;
		font-family: inherit;
		outline: none;
		transition: border-color 0.15s, background 0.2s;
		box-sizing: border-box;
	}
	input::placeholder {
		color: var(--text-tertiary);
	}
	input:focus {
		border-color: var(--accent);
	}
	.dropdown {
		position: absolute;
		top: calc(100% + 4px);
		left: 0;
		right: 0;
		background: var(--input-bg);
		border: 1px solid var(--input-border);
		border-radius: 10px;
		list-style: none;
		margin: 0;
		padding: 4px;
		z-index: 100;
		box-shadow: 0 4px 16px rgba(0,0,0,0.25);
		max-height: 300px;
		overflow-y: auto;
	}
	.dropdown li + li {
		margin-top: 2px;
	}
	.result-btn {
		display: flex;
		align-items: center;
		gap: 10px;
		width: 100%;
		padding: 8px;
		border: none;
		border-radius: 8px;
		background: transparent;
		color: var(--text);
		font-size: 0.8125rem;
		font-family: inherit;
		cursor: pointer;
		text-align: left;
	}
	.result-btn:hover,
	.result-btn.selected {
		background: var(--accent);
		color: #fff;
	}
	.thumb {
		width: 48px;
		height: 36px;
		border-radius: 4px;
		object-fit: cover;
		flex-shrink: 0;
	}
	.result-title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.add-btn {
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
	.add-btn:hover {
		background: var(--accent-hover);
	}
	.add-btn:disabled {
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
