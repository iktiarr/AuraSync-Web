import { writable } from 'svelte/store';

function createPlayerStore() {
    const { subscribe, set, update } = writable({
        isPlaying: false,
        currentSong: null,
        queue: [],
        queueIndex: -1,
        volume: 1.0,
    });

    return {
        subscribe,
        play: (song, queue = null) => update(state => {
            let newQueue = queue || state.queue;
            if (queue) {
                // If a new queue is provided, find the song index
                const index = newQueue.findIndex(s => s.id === song.id);
                return { ...state, isPlaying: true, currentSong: song, queue: newQueue, queueIndex: index !== -1 ? index : 0 };
            } else {
                // Just playing a song without a specific queue context
                if (state.queue.length === 0) newQueue = [song];
                return { ...state, isPlaying: true, currentSong: song, queue: newQueue, queueIndex: 0 };
            }
        }),
        pause: () => update(state => ({ ...state, isPlaying: false })),
        toggle: () => update(state => ({ ...state, isPlaying: !state.isPlaying })),
        next: () => update(state => {
            if (state.queue.length > 0 && state.queueIndex < state.queue.length - 1) {
                const nextIndex = state.queueIndex + 1;
                return { ...state, isPlaying: true, currentSong: state.queue[nextIndex], queueIndex: nextIndex };
            }
            // Stop if end of queue
            return { ...state, isPlaying: false, currentSong: null, queueIndex: -1 };
        }),
        prev: () => update(state => {
            if (state.queue.length > 0 && state.queueIndex > 0) {
                const prevIndex = state.queueIndex - 1;
                return { ...state, isPlaying: true, currentSong: state.queue[prevIndex], queueIndex: prevIndex };
            }
            return state;
        }),
        setVolume: (volume) => update(state => ({ ...state, volume }))
    };
}

export const playerStore = createPlayerStore();
