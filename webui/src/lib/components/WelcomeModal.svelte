<script lang="ts">
	import { getCurrentSong, getPlaying, getQueue, getListeners, formatTime } from '$lib/player.svelte.js';

	let { onjoin }: { onjoin: () => void } = $props();

	const song = $derived(getCurrentSong());
	const playing = $derived(getPlaying());
	const queue = $derived(getQueue());
	const listeners = $derived(getListeners());
	const others = $derived(Math.max(0, listeners - 1));
	const upNext = $derived(
		queue.filter((s) => s.id !== song?.id && s.status !== 'done').slice(0, 3)
	);
</script>

<div class="overlay">
	<div class="modal">
		{#if others === 0}
			<h1>You're the first one here!</h1>
			<p class="sub">Add music and share the link to invite friends.</p>
		{:else}
		    <h1>Music with me</h1>
			<p class="tagline">Listen together, in sync</p>
			<div class="stats">
				<span class="listener-count">{others}</span>
				<span class="listener-label">{others === 1 ? 'person' : 'people'} listening</span>
			</div>

			{#if playing && song}
				<div class="preview">
					<div class="section-label">Now Playing</div>
					<p class="current-song">{song.title || 'Loading...'}</p>
				</div>
			{/if}

			{#if upNext.length > 0}
				<div class="preview">
					<div class="section-label">Up Next</div>
					<ul class="queue-preview">
						{#each upNext as s (s.id)}
							<li>{s.title || s.url || '...'}</li>
						{/each}
					</ul>
				</div>
			{/if}
		{/if}

		<button class="join-btn" onclick={onjoin}>{others === 0 ? 'Start Session' : 'Join Session'}</button>
	</div>
</div>

<style>
	.overlay {
		position: fixed;
		inset: 0;
		z-index: 100;
		background: var(--overlay-bg);
		backdrop-filter: blur(12px);
		-webkit-backdrop-filter: blur(12px);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 20px;
	}
	.modal {
		background: var(--bg-card);
		border: 1px solid var(--border);
		border-radius: 20px;
		padding: 40px 32px 32px;
		max-width: 380px;
		width: 100%;
		text-align: center;
	}
	h1 {
		font-size: 1.25rem;
		font-weight: 600;
		color: var(--text);
		letter-spacing: -0.01em;
	}
	.tagline {
		font-size: 0.8125rem;
		color: var(--text-secondary);
		margin-top: 4px;
	}
	.sub {
		font-size: 0.8125rem;
		color: var(--text-tertiary);
		margin-top: 2px;
		margin-bottom: 14px;
		line-height: 1.5;
	}

	.stats {
		margin-top: 28px;
		margin-bottom: 28px;
	}
	.listener-count {
		display: block;
		font-size: 3rem;
		font-weight: 600;
		color: var(--text);
		line-height: 1;
	}
	.listener-label {
		display: block;
		font-size: 0.875rem;
		color: var(--text-secondary);
		margin-top: 6px;
	}

	.preview {
		text-align: left;
		margin-bottom: 20px;
	}
	.section-label {
		font-size: 0.625rem;
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--accent);
		margin-bottom: 8px;
	}
	.current-song {
		font-size: 0.8125rem;
		color: var(--text);
		line-height: 1.4;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.queue-preview {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.queue-preview li {
		font-size: 0.8125rem;
		color: var(--text-secondary);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		line-height: 1.4;
	}

	.join-btn {
		margin-top: 8px;
		width: 100%;
		padding: 14px 24px;
		border: none;
		border-radius: 12px;
		background: var(--accent);
		color: #fff;
		font-size: 0.9375rem;
		font-weight: 600;
		font-family: inherit;
		cursor: pointer;
		transition: background 0.15s, transform 0.1s;
	}
	.join-btn:hover {
		background: var(--accent-hover);
	}
	.join-btn:active {
		transform: scale(0.98);
	}
</style>
