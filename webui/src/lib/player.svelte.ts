import type { Song, FullState } from './types.js';

let queue = $state<Song[]>([]);
let currentSong = $state<Song | null>(null);
let playing = $state(false);
let listeners = $state(0);
let currentSongId = $state<string | null>(null);
let audioEl: HTMLAudioElement | null = null;
let progressInterval: ReturnType<typeof setInterval> | null = null;
let syncElapsed = $state(0);
let syncTime = $state(0);
let elapsed = $state(0);

let volume = $state(1);

export function getQueue() { return queue; }
export function getCurrentSong() { return currentSong; }
export function getPlaying() { return playing; }
export function getElapsed() { return elapsed; }
export function getListeners() { return listeners; }
export function getVolume() { return volume; }
export function setVolume(v: number) {
	volume = v;
	if (audioEl) audioEl.volume = v;
}

export function setAudioElement(el: HTMLAudioElement) {
	audioEl = el;
	audioEl.volume = volume;
}

export function formatTime(s: number): string {
	if (!s || s < 0) s = 0;
	const m = Math.floor(s / 60);
	const sec = Math.floor(s % 60);
	return m + ':' + String(sec).padStart(2, '0');
}

function statusLabel(s: string): string {
	switch (s) {
		case 'downloading': return 'Downloading...';
		case 'ready': return 'Ready';
		case 'playing': return 'Playing';
		case 'done': return 'Played';
		case 'error': return 'Error';
		default: return s;
	}
}

export { statusLabel };

function startProgressTimer() {
	if (progressInterval) clearInterval(progressInterval);
	progressInterval = setInterval(() => {
		if (syncTime > 0) {
			elapsed = syncElapsed + (Date.now() - syncTime) / 1000;
		}
	}, 250);
}

function stopProgressTimer() {
	if (progressInterval) {
		clearInterval(progressInterval);
		progressInterval = null;
	}
}

async function syncPlayback(st: FullState) {
	if (!audioEl) return;

	if (!st.playing || !st.currentSong) {
		audioEl.pause();
		currentSongId = null;
		return;
	}

	const song = st.currentSong;
	if (song.id !== currentSongId) {
		currentSongId = song.id;
		audioEl.src = '/audio/' + song.id;
		audioEl.load();
	}

	try {
		audioEl.currentTime = st.elapsed;
		await audioEl.play();
	} catch {
		console.log('Playback blocked by browser, click page to enable');
	}
}

function applyState(st: FullState) {
	queue = st.queue;
	currentSong = st.currentSong;
	playing = st.playing;
	listeners = st.listeners;

	if (st.playing && st.currentSong) {
		syncElapsed = st.elapsed;
		syncTime = Date.now();
		elapsed = st.elapsed;
		startProgressTimer();
	} else {
		syncElapsed = 0;
		syncTime = 0;
		elapsed = 0;
		stopProgressTimer();
	}

	syncPlayback(st);
}

export function connectSSE(): EventSource {
	const es = new EventSource('/api/events');
	es.onmessage = (e) => {
		try {
			const st: FullState = JSON.parse(e.data);
			applyState(st);
		} catch {
			// ignore parse errors (e.g. heartbeat comments)
		}
	};
	es.onerror = () => {
		es.close();
		setTimeout(() => connectSSE(), 3000);
	};
	return es;
}

export function tryResumeAudio() {
	if (audioEl && audioEl.paused && currentSongId) {
		audioEl.play().catch(() => {});
	}
}
