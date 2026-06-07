<script>
    import { onMount } from 'svelte';
    import { playerStore } from '$lib/stores/playerStore';
    import { authStore } from '$lib/stores/authStore';

    let trendingSongs = $state([
        { id: '1', title: 'Midnight City', artist: 'M83', cover_url: 'https://images.unsplash.com/photo-1614613535308-eb5fbd3d2c17?w=300&h=300&fit=crop' },
        { id: '2', title: 'Starboy', artist: 'The Weeknd', cover_url: 'https://images.unsplash.com/photo-1493225457124-a1a2a5f5f92c?w=300&h=300&fit=crop' },
        { id: '3', title: 'Blinding Lights', artist: 'The Weeknd', cover_url: 'https://images.unsplash.com/photo-1614613535308-eb5fbd3d2c17?w=300&h=300&fit=crop' },
        { id: '4', title: 'Levitating', artist: 'Dua Lipa', cover_url: 'https://images.unsplash.com/photo-1493225457124-a1a2a5f5f92c?w=300&h=300&fit=crop' }
    ]);

    let feedSongs = $state([]);

    onMount(async () => {
        // Mock fetch feed
        feedSongs = [
            { id: '5', title: 'New Upload', artist: 'Indie Band', uploaded_by: 'cooluser123', cover_url: 'https://images.unsplash.com/photo-1511671782779-c97d3d27a1d4?w=300&h=300&fit=crop' },
            { id: '6', title: 'Acoustic Cover', artist: 'Guitarist Pro', uploaded_by: 'musicfan', cover_url: 'https://images.unsplash.com/photo-1614613535308-eb5fbd3d2c17?w=300&h=300&fit=crop' }
        ];
    });

    function playSong(song) {
        playerStore.play(song);
    }
</script>

{#if !$authStore.isAuthenticated}
    <!-- Landing Page for Logged Out Users -->
    <div class="min-h-[80vh] flex flex-col items-center justify-center p-6 md:p-12 relative overflow-hidden">
        <!-- Abstract glowing blobs -->
        <div class="absolute top-0 right-0 w-[500px] h-[500px] bg-brand-primary/20 rounded-full blur-[120px] mix-blend-screen pointer-events-none"></div>
        <div class="absolute bottom-0 left-0 w-[500px] h-[500px] bg-blue-600/20 rounded-full blur-[120px] mix-blend-screen pointer-events-none"></div>
        
        <div class="relative z-10 text-center max-w-4xl mx-auto">
            <h1 class="text-5xl md:text-8xl font-black mb-6 tracking-tighter text-transparent bg-clip-text bg-gradient-to-br from-white to-white/60">
                Experience Music<br><span class="text-brand-primary">Like Never Before</span>
            </h1>
            <p class="text-lg md:text-2xl text-brand-light mb-10 max-w-2xl mx-auto leading-relaxed">
                AuraSync is the next generation social music platform. Import your tracks, discover new sounds, and connect with audiophiles globally.
            </p>
            <div class="flex flex-col sm:flex-row items-center justify-center space-y-4 sm:space-y-0 sm:space-x-6">
                <a href="/register" class="inline-block w-full sm:w-auto px-8 py-4 bg-brand-primary text-black text-lg font-bold rounded-full hover:scale-105 transition-transform shadow-[0_0_30px_rgba(29,185,84,0.4)]">
                    Start Listening For Free
                </a>
                <a href="/login" class="inline-block w-full sm:w-auto px-8 py-4 bg-white/10 backdrop-blur-md border border-white/10 text-white text-lg font-bold rounded-full hover:bg-white/20 transition-all">
                    Log In to Account
                </a>
            </div>
        </div>
    </div>
{:else}
    <!-- Home Feed for Logged In Users -->
    <div class="p-6 md:p-10 pb-32">
        <h1 class="text-3xl md:text-5xl font-extrabold mb-10 tracking-tight">Good evening</h1>

        <section class="mb-14">
            <h2 class="text-xl md:text-2xl font-bold mb-6 flex items-center space-x-2">
                <span class="material-icons text-brand-primary">local_fire_department</span>
                <span>Trending Now</span>
            </h2>
            <div class="flex overflow-x-auto space-x-6 pb-6 no-scrollbar snap-x">
                {#each trendingSongs as song}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="min-w-[160px] md:min-w-[200px] snap-start shrink-0 group cursor-pointer" onclick={() => playSong(song)}>
                        <div class="relative w-full aspect-square mb-4 rounded-xl overflow-hidden shadow-lg border border-white/5">
                            <img src={song.cover_url} alt={song.title} class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110" />
                            <div class="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center backdrop-blur-sm">
                                <button class="h-14 w-14 bg-brand-primary text-black rounded-full flex items-center justify-center hover:scale-110 transition-transform shadow-[0_0_20px_rgba(29,185,84,0.5)]">
                                    <span class="material-icons text-3xl">play_arrow</span>
                                </button>
                            </div>
                        </div>
                        <h3 class="font-bold text-white text-base md:text-lg truncate">{song.title}</h3>
                        <p class="text-sm text-brand-light truncate">{song.artist}</p>
                    </div>
                {/each}
            </div>
        </section>

        <section>
            <h2 class="text-xl md:text-2xl font-bold mb-6 flex items-center space-x-2">
                <span class="material-icons text-blue-400">explore</span>
                <span>From Your Network</span>
            </h2>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                {#each feedSongs as song}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="flex items-center p-3 md:p-4 rounded-xl bg-white/5 border border-white/5 hover:bg-white/10 hover:border-white/10 backdrop-blur-md transition-all group cursor-pointer shadow-md" onclick={() => playSong(song)}>
                        <div class="relative h-14 w-14 md:h-16 md:w-16 rounded-lg overflow-hidden mr-4 shadow">
                            <img src={song.cover_url} alt={song.title} class="w-full h-full object-cover" />
                            <div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
                                <span class="material-icons text-white">play_arrow</span>
                            </div>
                        </div>
                        <div class="flex-1 min-w-0">
                            <h4 class="text-white font-bold text-base md:text-lg truncate group-hover:text-brand-primary transition-colors">{song.title}</h4>
                            <p class="text-sm text-brand-light truncate">{song.artist}</p>
                        </div>
                        <div class="hidden md:flex flex-col items-end mr-6">
                            <span class="text-xs text-brand-light/70 uppercase tracking-wider font-semibold mb-1">Uploaded By</span>
                            <span class="text-sm text-white font-medium">{song.uploaded_by}</span>
                        </div>
                        <button class="h-10 w-10 rounded-full border border-white/20 flex items-center justify-center text-brand-light hover:text-white hover:border-white transition-all hover:bg-white/10">
                            <span class="material-icons text-sm">favorite_border</span>
                        </button>
                    </div>
                {/each}
            </div>
        </section>
    </div>
{/if}
