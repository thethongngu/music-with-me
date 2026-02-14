<script lang="ts">
	import { onMount } from 'svelte';
	import AddSong from '$lib/components/AddSong.svelte';
	import NowPlaying from '$lib/components/NowPlaying.svelte';
	import Queue from '$lib/components/Queue.svelte';
	import { setAudioElement, connectSSE, tryResumeAudio, getListeners } from '$lib/player.svelte.js';

	let audioEl: HTMLAudioElement;
	const listeners = $derived(getListeners());

	onMount(() => {
		setAudioElement(audioEl);
		const es = connectSSE();

		// Enable autoplay after first user interaction
		const handleClick = () => {
			tryResumeAudio();
			document.removeEventListener('click', handleClick);
		};
		document.addEventListener('click', handleClick);

		return () => {
			es.close();
			document.removeEventListener('click', handleClick);
		};
	});
</script>

<div class="container">
	<header>
		<h1>Music With Me</h1>
		<div class="listeners">Chillers: {listeners}</div>
	</header>
	<AddSong />
	<NowPlaying />
	<Queue />
</div>

<audio bind:this={audioEl} preload="auto"></audio>

<style>
	.container {
		max-width: 600px;
		margin: 0 auto;
		padding: 24px 16px;
	}
	header {
		text-align: center;
		margin-bottom: 24px;
	}
	h1 {
		font-size: 1.5rem;
		color: #fff;
	}
	.listeners {
		font-size: 13px;
		color: #888;
		margin-top: 4px;
	}
</style>
