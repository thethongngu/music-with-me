<script lang="ts">
	import { getCurrentSong, getPlaying, getElapsed, formatTime, getVolume, setVolume } from '$lib/player.svelte.js';

	const isPlaying = $derived(getPlaying());
	const elapsed = $derived(getElapsed());
	const song = $derived(getCurrentSong());
	const duration = $derived(song?.duration ?? 0);
	const progress = $derived(duration > 0 ? Math.min(100, (elapsed / duration) * 100) : 0);
	const volume = $derived(getVolume());
	const volumePct = $derived(Math.round(volume * 100));
</script>

<div class="now-playing">
	{#if isPlaying && song}
		<div class="label">Now Playing</div>
		<div class="title">{song.title || 'Loading...'}</div>
		<div class="progress-bar">
			<div class="fill" style="width: {progress}%"></div>
		</div>
		<div class="time-display">
			<span>{formatTime(elapsed)}</span>
			<span>{formatTime(duration)}</span>
		</div>
		<div class="volume">
			<span class="volume-icon">{volume === 0 ? '\u{1F507}' : volume < 0.5 ? '\u{1F509}' : '\u{1F50A}'}</span>
			<input
				type="range"
				min="0"
				max="1"
				step="0.01"
				value={volume}
				oninput={(e) => setVolume(Number(e.currentTarget.value))}
			/>
			<span class="volume-pct">{volumePct}%</span>
		</div>
	{:else}
		<div class="idle-message">No song playing. Add a YouTube link to get started.</div>
	{/if}
</div>

<style>
	.now-playing {
		background: #1a1a2e;
		border-radius: 12px;
		padding: 20px;
		margin-bottom: 24px;
	}
	.label {
		font-size: 12px;
		text-transform: uppercase;
		color: #888;
		letter-spacing: 1px;
		margin-bottom: 8px;
	}
	.title {
		font-size: 18px;
		font-weight: 600;
		color: #fff;
		margin-bottom: 12px;
		word-break: break-word;
	}
	.progress-bar {
		width: 100%;
		height: 4px;
		background: #333;
		border-radius: 2px;
		overflow: hidden;
		margin-bottom: 6px;
	}
	.fill {
		height: 100%;
		background: #5b5bf7;
		border-radius: 2px;
		transition: width 0.25s linear;
	}
	.time-display {
		display: flex;
		justify-content: space-between;
		font-size: 12px;
		color: #888;
	}
	.volume {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-top: 12px;
	}
	.volume-icon {
		font-size: 16px;
		width: 20px;
		text-align: center;
	}
	.volume-pct {
		font-size: 12px;
		color: #888;
		min-width: 32px;
		text-align: right;
	}
	.volume input[type='range'] {
		flex: 1;
		-webkit-appearance: none;
		appearance: none;
		height: 4px;
		background: #333;
		border-radius: 2px;
		outline: none;
		cursor: pointer;
	}
	.volume input[type='range']::-webkit-slider-thumb {
		-webkit-appearance: none;
		appearance: none;
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #5b5bf7;
		cursor: pointer;
	}
	.volume input[type='range']::-moz-range-thumb {
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #5b5bf7;
		border: none;
		cursor: pointer;
	}
	.idle-message {
		text-align: center;
		color: #666;
		padding: 20px;
	}
</style>
