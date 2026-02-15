export interface Song {
	id: string;
	title: string;
	url: string;
	videoId: string;
	duration: number;
	status: 'ready' | 'playing' | 'done' | 'error';
}

export interface FullState {
	currentSong: Song | null;
	currentIndex: number;
	elapsed: number;
	serverTime: number;
	playing: boolean;
	listeners: number;
	queue: Song[];
}
