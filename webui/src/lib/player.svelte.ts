import type { Song, FullState } from './types.js';
import { reportDuration, voteSkip } from './api.js';

let queue = $state<Song[]>([]);
let currentSong = $state<Song | null>(null);
let playing = $state(false);
let listeners = $state(0);
let currentSongId = $state<string | null>(null);
let progressInterval: ReturnType<typeof setInterval> | null = null;
let syncElapsed = $state(0);
let syncTime = $state(0);
let elapsed = $state(0);

let skipVotes = $state(0);
let skipThreshold = $state(1);
let hasVoted = $state(false);
let lastVotedSongId: string | null = null;
const clientId = crypto.randomUUID();

let volume = $state(20);
let ytPlayer: YT.Player | null = null;
let playerReady = false;
let pendingPlay = false;
let durationReported = $state<string | null>(null);
let unlocked = $state(false);
let isMobile = false;

declare global {
	interface Window {
		onYouTubeIframeAPIReady: () => void;
		YT: typeof YT;
	}
}

export function getQueue() { return queue; }
export function getCurrentSong() { return currentSong; }
export function getPlaying() { return playing; }
export function getElapsed() { return elapsed; }
export function getListeners() { return listeners; }
export function getVolume() { return volume; }
export function getUnlocked() { return unlocked; }
export function getIsMobile() { return isMobile; }
export function getSkipVotes() { return skipVotes; }
export function getSkipThreshold() { return skipThreshold; }
export function getHasVoted() { return hasVoted; }
export function voteToSkip() {
	hasVoted = !hasVoted;
	lastVotedSongId = currentSong?.id ?? null;
	voteSkip(clientId);
}
export function setVolume(v: number) {
	volume = v;
	if (ytPlayer && playerReady) ytPlayer.setVolume(v);
}

export function initPlayer(containerId: string) {
	isMobile = /iPhone|iPad|iPod|Android/i.test(navigator.userAgent);
	// Load YouTube IFrame API script if not already loaded
	if (!window.YT) {
		const tag = document.createElement('script');
		tag.src = 'https://www.youtube.com/iframe_api';
		document.head.appendChild(tag);
		window.onYouTubeIframeAPIReady = () => createPlayer(containerId);
	} else {
		createPlayer(containerId);
	}
}

function createPlayer(containerId: string) {
	ytPlayer = new YT.Player(containerId, {
		height: '100%',
		width: '100%',
		playerVars: {
			autoplay: 1,
			controls: isMobile ? 1 : 0,
			disablekb: 1,
			modestbranding: 1,
			playsinline: 1,
			rel: 0,
			iv_load_policy: 3,
			showinfo: 0,
		},
		events: {
			onReady: () => {
				playerReady = true;
				ytPlayer!.unMute();
				ytPlayer!.setVolume(volume);
				// If there's already a song playing, sync to it
				if (currentSong && playing) {
					ytPlayer!.loadVideoById(currentSong.videoId, syncElapsed);
				}
				// If user already clicked Join before player was ready, play now
				if (pendingPlay) {
					pendingPlay = false;
					tryResumePlayback();
				}
			},
			onStateChange: (event: YT.OnStateChangeEvent) => {
				if (event.data === YT.PlayerState.PLAYING) {
					// Mark player as unlocked on first play (critical for iOS)
					if (!unlocked) {
						unlocked = true;
					}
					// Ensure player is unmuted and volume is correct
					// (browser autoplay policy can silently mute the player)
					if (ytPlayer!.isMuted()) {
						ytPlayer!.unMute();
					}
					ytPlayer!.setVolume(volume);
					// Report duration once per song
					const dur = ytPlayer!.getDuration();
					if (dur > 0 && currentSong && durationReported !== currentSong.id) {
						durationReported = currentSong.id;
						reportDuration(currentSong.id, dur);
					}
				}
			}
		}
	});
}

export function formatTime(s: number): string {
	if (!s || s < 0) s = 0;
	const m = Math.floor(s / 60);
	const sec = Math.floor(s % 60);
	return m + ':' + String(sec).padStart(2, '0');
}

function statusLabel(s: string): string {
	switch (s) {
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

function syncPlayback(st: FullState) {
	if (!ytPlayer || !playerReady) return;

	if (!st.playing || !st.currentSong) {
		ytPlayer.stopVideo();
		currentSongId = null;
		return;
	}

	const song = st.currentSong;
	if (song.id !== currentSongId) {
		currentSongId = song.id;
		durationReported = null;
		ytPlayer.loadVideoById(song.videoId, st.elapsed);
	} else {
		// Same song — check sync tolerance (~3s)
		const playerTime = ytPlayer.getCurrentTime();
		if (Math.abs(playerTime - st.elapsed) > 3) {
			ytPlayer.seekTo(st.elapsed, true);
		}
	}
}

function applyState(st: FullState) {
	queue = st.queue;
	currentSong = st.currentSong;
	playing = st.playing;
	listeners = st.listeners;
	skipVotes = st.skipVotes;
	skipThreshold = st.skipThreshold;

	// Reset vote when song changes
	if (currentSong?.id !== lastVotedSongId) {
		hasVoted = false;
	}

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

export function tryResumePlayback() {
	if (!ytPlayer || !playerReady) {
		// Player not ready yet — set flag so onReady triggers playback
		pendingPlay = true;
		return;
	}
	if (currentSongId) {
		const playerState = ytPlayer.getPlayerState();
		if (playerState !== YT.PlayerState.PLAYING) {
			ytPlayer.playVideo();
		}
	}
}
