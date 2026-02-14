<script lang="ts">
	import { getQueue, formatTime, statusLabel } from '$lib/player.svelte.js';

	const queue = $derived(getQueue());
</script>

<div class="queue-section">
	<h2>Queue</h2>
	<ul class="queue-list">
		{#each queue as song, i (song.id)}
			<li class="queue-item" class:is-done={song.status === 'done'}>
				<span class="num">{i + 1}</span>
				<div class="info">
					<div class="song-title">{song.title || song.url || '...'}</div>
					<div class="song-status status-{song.status}">
						{statusLabel(song.status)}{song.duration ? ` \u00b7 ${formatTime(song.duration)}` : ''}
					</div>
				</div>
			</li>
		{/each}
	</ul>
</div>

<style>
	.queue-section h2 {
		font-size: 14px;
		text-transform: uppercase;
		color: #888;
		letter-spacing: 1px;
		margin-bottom: 12px;
	}
	.queue-list {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	.queue-item {
		display: flex;
		align-items: center;
		padding: 10px 12px;
		border-radius: 8px;
		margin-bottom: 4px;
		gap: 12px;
	}
	.queue-item:hover {
		background: #1a1a1a;
	}
	.num {
		font-size: 14px;
		color: #555;
		min-width: 24px;
		text-align: center;
	}
	.info {
		flex: 1;
		min-width: 0;
	}
	.song-title {
		font-size: 14px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.song-status {
		font-size: 12px;
		color: #666;
	}
	:global(.status-downloading) { color: #f0a030; }
	:global(.status-ready) { color: #50c050; }
	:global(.status-playing) { color: #5b5bf7; }
	:global(.status-done) { color: #555; }
	:global(.status-error) { color: #e04040; }
	.is-done {
		opacity: 0.4;
	}
</style>
