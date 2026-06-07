<script>
    import { authStore } from '$lib/stores/authStore';
    import { playerStore } from '$lib/stores/playerStore';
    import { onMount } from 'svelte';

    let songs = $state([]);
    let loading = $state(true);
    let error = $state('');

    onMount(async () => {
        if ($authStore.user?.username) {
            fetchLibrary();
        } else {
            // Wait for authStore to init
            const unsubscribe = authStore.subscribe(state => {
                if (state.isAuthenticated && state.user?.username) {
                    fetchLibrary();
                    unsubscribe();
                }
            });
        }
    });

    async function fetchLibrary() {
        loading = true;
        error = '';
        try {
            const res = await fetch(`/api/users/profile?username=${$authStore.user.username}`);
            if (!res.ok) throw new Error("Failed to load library");
            const data = await res.json();
            songs = data.songs || [];
        } catch (err) {
            error = err.message;
        } finally {
            loading = false;
        }
    }

    function playSong(song, index) {
        playerStore.play(song, songs);
    }
</script>

<div class="p-6 md:p-12 pb-32 max-w-5xl mx-auto min-h-screen">
    <!-- Header -->
    <div class="flex items-end space-x-6 mb-10">
        <div class="w-32 h-32 md:w-48 md:h-48 bg-gradient-to-br from-brand-primary to-blue-600 rounded-3xl shadow-2xl flex items-center justify-center shrink-0 border border-white/10">
            <span class="material-icons text-7xl md:text-9xl text-white/50">library_music</span>
        </div>
        <div class="pb-2">
            <h4 class="text-sm font-bold text-white/70 uppercase tracking-widest mb-2">Playlist</h4>
            <h1 class="text-4xl md:text-7xl font-black text-white tracking-tighter mb-4">My Library</h1>
            <p class="text-brand-light font-medium">{songs.length} Tracks • Uploaded by you</p>
        </div>
    </div>

    {#if loading}
        <div class="flex items-center justify-center h-64">
            <div class="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-brand-primary"></div>
        </div>
    {:else if error}
        <div class="bg-red-500/20 border border-red-500/50 text-red-200 p-4 rounded-xl text-center font-medium backdrop-blur-md">
            {error}
        </div>
    {:else if songs.length === 0}
        <div class="text-center py-16 bg-white/5 rounded-3xl border border-white/5 border-dashed">
            <span class="material-icons text-6xl text-brand-light mb-4">music_off</span>
            <h3 class="text-2xl font-bold text-white mb-2">Your library is empty</h3>
            <p class="text-brand-light mb-6">You haven't uploaded any tracks yet.</p>
            <a href="/upload" class="inline-block px-8 py-3 bg-brand-primary text-black font-bold rounded-full hover:scale-105 transition-transform">
                Upload First Track
            </a>
        </div>
    {:else}
        <!-- Table Header -->
        <div class="flex items-center px-4 py-2 border-b border-white/10 text-brand-light text-sm font-bold tracking-wider mb-2">
            <div class="w-12 text-center">#</div>
            <div class="flex-1">Title</div>
            <div class="w-48 hidden md:block">Artist</div>
            <div class="w-12 text-center"><span class="material-icons text-lg">schedule</span></div>
        </div>

        <!-- Track List -->
        <div class="space-y-1">
            {#each songs as song, index}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div 
                    class="flex items-center px-4 py-3 rounded-xl hover:bg-white/10 transition-colors group cursor-pointer {$playerStore.currentSong?.id === song.id ? 'bg-white/5' : ''}" 
                    onclick={() => playSong(song, index)}
                >
                    <div class="w-12 text-center relative flex items-center justify-center">
                        {#if $playerStore.currentSong?.id === song.id && $playerStore.isPlaying}
                            <span class="material-icons text-brand-primary text-xl animate-pulse">equalizer</span>
                        {:else}
                            <span class="text-brand-light font-medium group-hover:hidden">{$playerStore.currentSong?.id === song.id ? '' : index + 1}</span>
                            <span class="material-icons text-brand-primary text-2xl hidden group-hover:block">play_arrow</span>
                        {/if}
                    </div>
                    
                    <div class="flex-1 flex items-center pr-4 min-w-0">
                        <div class="h-10 w-10 md:h-12 md:w-12 bg-white/10 rounded-md overflow-hidden mr-4 shrink-0 flex items-center justify-center shadow-md">
                            {#if song.cover_url}
                                <img src={song.cover_url} alt={song.title} class="w-full h-full object-cover">
                            {:else}
                                <span class="material-icons text-white/50">music_note</span>
                            {/if}
                        </div>
                        <div class="truncate">
                            <h4 class="text-white font-bold text-base truncate {$playerStore.currentSong?.id === song.id ? 'text-brand-primary' : ''}">{song.title}</h4>
                            <p class="text-sm text-brand-light truncate md:hidden">{song.artist}</p>
                        </div>
                    </div>
                    
                    <div class="w-48 hidden md:block text-brand-light text-sm truncate pr-4">
                        {song.artist}
                    </div>
                    
                    <div class="w-12 text-center">
                        <button class="text-brand-light hover:text-white transition-colors opacity-0 group-hover:opacity-100">
                            <span class="material-icons text-xl">favorite_border</span>
                        </button>
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>
