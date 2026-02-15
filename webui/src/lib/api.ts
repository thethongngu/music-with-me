import type { Song } from './types.js';

export async function addToQueue(url: string): Promise<Song | null> {
	try {
		const res = await fetch('/api/queue', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ url })
		});
		return await res.json();
	} catch {
		return null;
	}
}

export async function reportDuration(id: string, duration: number): Promise<void> {
	try {
		await fetch('/api/duration', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ id, duration })
		});
	} catch {
		// ignore
	}
}
