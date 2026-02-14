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
