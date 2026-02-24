<script lang="ts">
	import { getCurrentSong, getPlaying, getElapsed, formatTime, getVolume, setVolume, getUnlocked, getIsMobile, getSkipVotes, getSkipThreshold, getHasVoted, voteToSkip } from '$lib/player.svelte.js';

	const isPlaying = $derived(getPlaying());
	const elapsed = $derived(getElapsed());
	const song = $derived(getCurrentSong());
	const duration = $derived(song?.duration ?? 0);
	const progress = $derived(duration > 0 ? Math.min(100, (elapsed / duration) * 100) : 0);
	const volume = $derived(getVolume());
	const playerUnlocked = $derived(getUnlocked());
	const mobile = $derived(getIsMobile());
	const skipVoteCount = $derived(getSkipVotes());
	const skipThreshold = $derived(getSkipThreshold());
	const voted = $derived(getHasVoted());
	// On mobile, force-show video until player is unlocked so user can tap play
	const needsTap = $derived(mobile && !playerUnlocked && isPlaying && !!song);
	let showVideo = $state(false);
	const videoVisible = $derived(needsTap || (isPlaying && !!song && showVideo));

	let trackEl: HTMLDivElement;
	let dragging = $state(false);

	function updateVolumeFromY(clientY: number) {
		const rect = trackEl.getBoundingClientRect();
		const ratio = 1 - (clientY - rect.top) / rect.height;
		setVolume(Math.round(Math.max(0, Math.min(100, ratio * 100))));
	}

	function onTrackPointerDown(e: PointerEvent) {
		e.preventDefault();
		dragging = true;
		(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
		updateVolumeFromY(e.clientY);
	}

	function onTrackPointerMove(e: PointerEvent) {
		if (!dragging) return;
		updateVolumeFromY(e.clientY);
	}

	function onTrackPointerUp() {
		dragging = false;
	}
</script>

<div class="now-playing">
	{#if isPlaying && song}
		<div class="header">
			<div class="meta">
				<span class="label">Now Playing</span>
				<h2 class="title">{song.title || 'Loading...'}</h2>
			</div>
			<div class="header-actions">
				<button
					class="header-btn"
					class:voted
					title={voted ? 'Unvote skip' : 'Vote to skip'}
					onclick={() => voteToSkip()}
				>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="5 4 15 12 5 20 5 4"/><line x1="19" y1="5" x2="19" y2="19"/></svg>
					Skip {skipVoteCount}/{skipThreshold}
				</button>
				<button class="header-btn" class:active={showVideo} title={showVideo ? 'Hide video' : 'Show video'} onclick={() => showVideo = !showVideo}>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="5" width="14" height="14" rx="2"/><path d="M22 7l-6 4 6 4V7z"/></svg>
				</button>
			</div>
		</div>
	{/if}

	{#if needsTap}
		<p class="tap-hint">Tap the video to start playback</p>
	{/if}

	<!-- yt-player MUST live outside any {#if} block so Svelte never destroys it -->
	<div class="video-container" class:hidden={!videoVisible} class:locked={playerUnlocked}>
		<div id="yt-player"></div>
	</div>

	{#if isPlaying && song}
		<div class="controls-row">
			<div class="progress-group">
				<div class="progress-bar">
					<div class="fill" style="width: {progress}%"></div>
				</div>
				<div class="time-row">
					<span>{formatTime(elapsed)}</span>
					<span>{formatTime(duration)}</span>
				</div>
			</div>
			<div class="volume-wrap">
				<button class="volume-btn" title="Mute" onclick={() => setVolume(volume > 0 ? 0 : 20)}>
					{#if volume === 0}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><line x1="23" y1="9" x2="17" y2="15"/><line x1="17" y1="9" x2="23" y2="15"/></svg>
					{:else if volume < 50}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
					{:else}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M19.07 4.93a10 10 0 0 1 0 14.14"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
					{/if}
				</button>
				<div class="volume-popup">
					<div class="volume-card">
						<span class="volume-label">{volume}</span>
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							class="volume-track"
							bind:this={trackEl}
							onpointerdown={onTrackPointerDown}
							onpointermove={onTrackPointerMove}
							onpointerup={onTrackPointerUp}
							onpointercancel={onTrackPointerUp}
						>
							<div class="volume-track-fill" style="height: {volume}%"></div>
							<div class="volume-thumb" style="bottom: {volume}%"></div>
						</div>
					</div>
				</div>
			</div>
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

	.header-actions {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-shrink: 0;
	}

	/* Unified style for skip + video buttons */
	.header-btn {
		display: flex;
		align-items: center;
		gap: 5px;
		background: none;
		border: 1px solid var(--border);
		border-radius: 8px;
		color: var(--text-secondary);
		font-size: 0.6875rem;
		font-weight: 500;
		padding: 6px 10px;
		height: 32px;
		cursor: pointer;
		transition: color 0.15s, border-color 0.15s, opacity 0.15s, background 0.15s;
		white-space: nowrap;
	}
	.header-btn:hover {
		color: var(--text);
		border-color: var(--text-tertiary);
	}
	.header-btn.voted {
		background: var(--accent);
		border-color: var(--accent);
		color: #fff;
	}
	.header-btn.voted:hover {
		opacity: 0.85;
	}
	.header-btn.active {
		color: var(--accent);
		border-color: var(--accent);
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
		pointer-events: none;
	}
	.video-container.locked::after {
		pointer-events: all;
	}
	.video-container.hidden {
		display: none;
	}

	/* --- Controls row: progress bar + volume icon --- */
	.controls-row {
		display: flex;
		align-items: flex-start;
		gap: 10px;
	}
	.progress-group {
		flex: 1;
		min-width: 0;
		padding-top: 10px;
	}

	.progress-bar {
		width: 100%;
		height: 3px;
		background: var(--progress-bg);
		border-radius: 2px;
		overflow: hidden;
		cursor: default;
		opacity: 0.5;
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

	/* --- Volume: icon + vertical popup slider --- */
	.volume-wrap {
		position: relative;
		flex-shrink: 0;
	}
	.volume-btn {
		background: none;
		border: none;
		color: var(--text-secondary);
		width: 24px;
		height: 24px;
		padding: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: color 0.15s;
	}
	.volume-btn:hover {
		color: var(--text);
	}

	/* Outer popup: includes invisible padding to bridge gap */
	.volume-popup {
		position: absolute;
		bottom: 100%;
		left: 50%;
		transform: translateX(-50%);
		padding-bottom: 8px;
		opacity: 0;
		pointer-events: none;
		transition: opacity 0.15s;
		z-index: 10;
	}
	.volume-wrap:hover .volume-popup {
		opacity: 1;
		pointer-events: auto;
	}

	/* Card that holds the custom slider */
	.volume-card {
		background: var(--bg-card);
		border: 1px solid var(--border);
		border-radius: 10px;
		padding: 10px 12px 12px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
	}
	.volume-label {
		font-size: 0.6875rem;
		font-weight: 600;
		color: var(--text);
		font-variant-numeric: tabular-nums;
		line-height: 1;
	}

	/* Custom track */
	.volume-track {
		position: relative;
		width: 4px;
		height: 80px;
		background: var(--progress-bg);
		border-radius: 2px;
		cursor: pointer;
		touch-action: none;
	}
	.volume-track-fill {
		position: absolute;
		bottom: 0;
		left: 0;
		width: 100%;
		border-radius: 2px;
		background: var(--accent);
		transition: height 0.05s linear;
	}
	.volume-thumb {
		position: absolute;
		left: 50%;
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: var(--accent);
		transform: translate(-50%, 50%);
		transition: bottom 0.05s linear, box-shadow 0.15s;
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 20%, transparent);
	}
	.volume-track:hover .volume-thumb {
		box-shadow: 0 0 0 5px color-mix(in srgb, var(--accent) 25%, transparent);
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
	.tap-hint {
		text-align: center;
		font-size: 0.75rem;
		color: var(--accent);
		font-weight: 500;
		margin-bottom: 8px;
		animation: pulse 1.5s ease-in-out infinite;
	}
	@keyframes pulse {
		0%, 100% { opacity: 1; }
		50% { opacity: 0.5; }
	}
</style>
