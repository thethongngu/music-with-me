<script lang="ts">
	import { getCurrentSong, getPlaying, getElapsed, formatTime, getVolume, setVolume } from '$lib/player.svelte.js';

	const isPlaying = $derived(getPlaying());
	const elapsed = $derived(getElapsed());
	const song = $derived(getCurrentSong());
	const duration = $derived(song?.duration ?? 0);
	const progress = $derived(duration > 0 ? Math.min(100, (elapsed / duration) * 100) : 0);
	const volume = $derived(getVolume());
	let showVideo = $state(false);
</script>

<div class="now-playing">
	{#if isPlaying && song}
		<div class="header">
			<div class="meta">
				<span class="label">Now Playing</span>
				<h2 class="title">{song.title || 'Loading...'}</h2>
			</div>
			<button class="icon-btn" title={showVideo ? 'Hide video' : 'Show video'} onclick={() => showVideo = !showVideo}>
				{#if showVideo}
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>
				{:else}
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
				{/if}
			</button>
		</div>
	{/if}

	<!-- yt-player MUST live outside any {#if} block so Svelte never destroys it -->
	<div class="video-container" class:hidden={!isPlaying || !song || !showVideo}>
		<div id="yt-player"></div>
	</div>

	{#if isPlaying && song}
		<div class="progress-bar">
			<div class="fill" style="width: {progress}%"></div>
		</div>
		<div class="time-row">
			<span>{formatTime(elapsed)}</span>
			<span>{formatTime(duration)}</span>
		</div>

		<div class="controls">
			<button class="icon-btn volume-btn" title="Mute" onclick={() => setVolume(volume > 0 ? 0 : 20)}>
				{#if volume === 0}
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><line x1="23" y1="9" x2="17" y2="15"/><line x1="17" y1="9" x2="23" y2="15"/></svg>
				{:else if volume < 50}
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
				{:else}
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M19.07 4.93a10 10 0 0 1 0 14.14"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
				{/if}
			</button>
			<input
				type="range"
				min="0"
				max="100"
				step="1"
				value={volume}
				oninput={(e) => setVolume(Number(e.currentTarget.value))}
			/>
			<span class="volume-value">{volume}%</span>
		</div>
	{:else}
		<div class="idle">
			<p>No song playing</p>
			<p class="idle-sub">Paste a YouTube link above to get started</p>
		</div>
	{/if}
</div>

<style>
	.now-playing {
		background: var(--bg-card);
		border: 1px solid var(--border);
		border-radius: 14px;
		padding: 16px;
		transition: background 0.2s, border-color 0.2s;
	}

	.header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 12px;
		margin-bottom: 14px;
	}
	.meta {
		min-width: 0;
	}
	.label {
		display: block;
		font-size: 0.625rem;
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--accent);
		margin-bottom: 4px;
	}
	.title {
		font-size: 0.9375rem;
		font-weight: 600;
		color: var(--text);
		line-height: 1.4;
		word-break: break-word;
	}

	.icon-btn {
		flex-shrink: 0;
		background: none;
		border: 1px solid var(--border);
		border-radius: 8px;
		color: var(--text-secondary);
		width: 34px;
		height: 34px;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: color 0.15s, border-color 0.15s;
	}
	.icon-btn:hover {
		color: var(--text);
		border-color: var(--text-tertiary);
	}

	.video-container {
		position: relative;
		width: 100%;
		padding-bottom: 56.25%;
		margin-bottom: 14px;
		border-radius: 10px;
		overflow: hidden;
		background: #000;
	}
	.video-container :global(iframe) {
		position: absolute;
		top: 0;
		left: 0;
		width: 100%;
		height: 100%;
	}
	.video-container::after {
		content: '';
		position: absolute;
		top: 0;
		left: 0;
		width: 100%;
		height: 100%;
		z-index: 1;
	}
	.video-container.hidden {
		display: none;
	}

	.progress-bar {
		width: 100%;
		height: 3px;
		background: var(--progress-bg);
		border-radius: 2px;
		overflow: hidden;
	}
	.fill {
		height: 100%;
		background: var(--accent);
		border-radius: 2px;
		transition: width 0.25s linear;
	}
	.time-row {
		display: flex;
		justify-content: space-between;
		font-size: 0.6875rem;
		color: var(--text-tertiary);
		margin-top: 6px;
		font-variant-numeric: tabular-nums;
	}

	.controls {
		display: flex;
		align-items: center;
		gap: 10px;
		margin-top: 14px;
	}
	.volume-btn {
		border: none;
		width: 28px;
		height: 28px;
	}
	.volume-value {
		font-size: 0.6875rem;
		color: var(--text-tertiary);
		min-width: 30px;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}
	.controls input[type='range'] {
		flex: 1;
		-webkit-appearance: none;
		appearance: none;
		height: 3px;
		background: var(--volume-track);
		border-radius: 2px;
		outline: none;
		cursor: pointer;
	}
	.controls input[type='range']::-webkit-slider-thumb {
		-webkit-appearance: none;
		appearance: none;
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: var(--accent);
		cursor: pointer;
		transition: transform 0.1s;
	}
	.controls input[type='range']::-webkit-slider-thumb:hover {
		transform: scale(1.2);
	}
	.controls input[type='range']::-moz-range-thumb {
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: var(--accent);
		border: none;
		cursor: pointer;
	}

	.idle {
		text-align: center;
		padding: 28px 16px;
	}
	.idle p {
		color: var(--text-tertiary);
		font-size: 0.8125rem;
		font-weight: 500;
	}
	.idle-sub {
		margin-top: 4px;
		font-weight: 400 !important;
		font-size: 0.75rem !important;
	}
</style>
