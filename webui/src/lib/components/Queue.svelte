<script lang="ts">
	import { getQueue, getCurrentSong, formatTime, statusLabel } from '$lib/player.svelte.js';

	const queue = $derived(getQueue());
	const currentSong = $derived(getCurrentSong());
	const upNext = $derived(
		queue.filter((s) => s.status !== 'done' && s.status !== 'playing' && s.id !== currentSong?.id)
	);
</script>

{#if upNext.length > 0}
	<div class="queue">
		<h2>Up Next</h2>
		<ul>
			{#each upNext as song, i (song.id)}
				<li>
					<span class="index">{i + 1}</span>
					<div class="song-info">
						<p class="song-title">{song.title || song.url || '...'}</p>
						<p class="song-meta status-{song.status}">
							{statusLabel(song.status)}{song.duration ? ` \u00b7 ${formatTime(song.duration)}` : ''}
						</p>
					</div>
				</li>
			{/each}
		</ul>
	</div>
{/if}

<style>
	.queue {
		background: var(--bg-card);
		border: 1px solid var(--border);
		border-radius: 14px;
		padding: 16px;
		transition: background 0.2s, border-color 0.2s;
	}
	h2 {
		font-size: 0.625rem;
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--text-secondary);
		margin-bottom: 12px;
	}
	ul {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	li {
		display: flex;
		align-items: center;
		padding: 10px 8px;
		border-radius: 8px;
		gap: 12px;
		transition: background 0.1s;
	}
	li:hover {
		background: var(--bg-card-hover);
	}
.index {
		font-size: 0.75rem;
		color: var(--text-tertiary);
		min-width: 20px;
		text-align: center;
		font-variant-numeric: tabular-nums;
	}
	.song-info {
		flex: 1;
		min-width: 0;
	}
	.song-title {
		font-size: 0.8125rem;
		color: var(--text);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		line-height: 1.4;
	}
	.song-meta {
		font-size: 0.6875rem;
		color: var(--text-tertiary);
		margin-top: 2px;
	}
	:global(.status-downloading) { color: #f0a030 !important; }
	:global(.status-ready) { color: #34d399 !important; }
	:global(.status-playing) { color: #6c6cf5 !important; }
	:global(.status-done) { color: var(--text-tertiary) !important; }
	:global(.status-error) { color: #ef4444 !important; }
</style>
