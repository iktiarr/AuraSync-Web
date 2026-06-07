<script>
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/authStore';
    import { playerStore } from '$lib/stores/playerStore';
    import { onMount } from 'svelte';

    let username = $derived($page.params.username);
    
    let profile = $state(null);
    let loading = $state(true);
    let error = $state('');

    // Edit state
    let isEditing = $state(false);
    let editBio = $state('');
    let editAvatar = $state('');
    let saveLoading = $state(false);

    $effect(() => {
        if (username) {
            fetchProfile();
        }
    });

    async function fetchProfile() {
        loading = true;
        error = '';
        try {
            const res = await fetch(`/api/users/profile?username=${username}`);
            if (!res.ok) {
                if (res.status === 404) throw new Error("User not found");
                throw new Error("Failed to load profile");
            }
            profile = await res.json();
            editBio = profile.bio || '';
            editAvatar = profile.avatar_url || '';
        } catch (err) {
            error = err.message;
        } finally {
            loading = false;
        }
    }

    async function saveProfile(e) {
        e.preventDefault();
        saveLoading = true;
        try {
            const res = await fetch('/api/users/profile', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${$authStore.token}`
                },
                body: JSON.stringify({
                    avatar_url: editAvatar,
                    bio: editBio
                })
            });

            if (!res.ok) throw new Error("Failed to update profile");
            
            profile.bio = editBio;
            profile.avatar_url = editAvatar;
            isEditing = false;
        } catch (err) {
            alert(err.message);
        } finally {
            saveLoading = false;
        }
    }

    function playSong(song) {
        playerStore.play(song);
    }
</script>

<div class="p-6 md:p-12 pb-32">
    {#if loading}
        <div class="flex items-center justify-center h-64">
            <div class="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-brand-primary"></div>
        </div>
    {:else if error}
        <div class="flex flex-col items-center justify-center h-64 text-center">
            <span class="material-icons text-6xl text-red-500 mb-4">error_outline</span>
            <h2 class="text-2xl font-bold text-white mb-2">{error}</h2>
            <a href="/" class="text-brand-primary hover:underline">Return to Home</a>
        </div>
    {:else if profile}
        <!-- Profile Header -->
        <div class="relative overflow-hidden rounded-3xl bg-black/40 border border-white/10 p-8 md:p-12 mb-10 backdrop-blur-xl shadow-2xl group">
            <div class="absolute -inset-0.5 bg-gradient-to-br from-brand-primary/20 to-blue-500/20 opacity-50 blur-xl pointer-events-none group-hover:opacity-80 transition-opacity duration-700"></div>
            
            <div class="relative z-10 flex flex-col md:flex-row items-center md:items-end space-y-6 md:space-y-0 md:space-x-8">
                <!-- Avatar -->
                <div class="relative w-32 h-32 md:w-48 md:h-48 rounded-full overflow-hidden border-4 border-black shadow-xl shrink-0 bg-white/10 flex items-center justify-center">
                    {#if profile.avatar_url}
                        <img src={profile.avatar_url} alt={profile.username} class="w-full h-full object-cover">
                    {:else}
                        <span class="material-icons text-6xl text-white/50">person</span>
                    {/if}
                    {#if isEditing}
                        <div class="absolute inset-0 bg-black/60 flex items-center justify-center">
                            <span class="material-icons text-white">camera_alt</span>
                        </div>
                    {/if}
                </div>

                <div class="flex-1 text-center md:text-left">
                    <p class="text-sm font-bold tracking-widest text-brand-light uppercase mb-1">Profile</p>
                    <h1 class="text-4xl md:text-7xl font-black text-white tracking-tighter mb-4">{profile.username}</h1>
                    
                    <div class="flex items-center justify-center md:justify-start space-x-6 text-sm text-brand-light mb-4">
                        <div><strong class="text-white">{profile.followers}</strong> Followers</div>
                        <div><strong class="text-white">{profile.following}</strong> Following</div>
                        <div><strong class="text-white">{profile.songs.length}</strong> Tracks</div>
                    </div>

                    {#if !isEditing}
                        <p class="text-brand-light max-w-2xl text-sm md:text-base italic">{profile.bio || 'No bio yet.'}</p>
                    {/if}
                </div>

                <div class="shrink-0 flex flex-col space-y-3">
                    {#if $authStore.isAuthenticated && $authStore.user?.username === profile.username}
                        {#if !isEditing}
                            <button onclick={() => isEditing = true} class="px-6 py-2 bg-white/10 hover:bg-white/20 border border-white/20 text-white font-bold rounded-full transition-all">
                                Edit Profile
                            </button>
                        {:else}
                            <button onclick={() => isEditing = false} class="px-6 py-2 bg-white/10 hover:bg-white/20 border border-white/20 text-white font-bold rounded-full transition-all">
                                Cancel
                            </button>
                        {/if}
                    {:else if $authStore.isAuthenticated}
                        <button class="px-8 py-3 bg-brand-primary text-black font-bold rounded-full hover:scale-105 transition-transform shadow-[0_0_20px_rgba(29,185,84,0.3)]">
                            Follow
                        </button>
                    {/if}
                </div>
            </div>
        </div>

        <!-- Edit Form -->
        {#if isEditing}
            <div class="mb-10 bg-black/40 border border-brand-primary/30 p-6 rounded-2xl backdrop-blur-md">
                <h3 class="text-xl font-bold text-white mb-4">Edit Profile</h3>
                <form onsubmit={saveProfile} class="space-y-4">
                    <div>
                        <label class="block text-sm text-brand-light mb-1">Avatar URL</label>
                        <input type="text" bind:value={editAvatar} class="w-full bg-black/50 border border-white/10 rounded-lg p-3 text-white focus:border-brand-primary focus:outline-none" placeholder="https://example.com/avatar.jpg">
                    </div>
                    <div>
                        <label class="block text-sm text-brand-light mb-1">Bio</label>
                        <textarea bind:value={editBio} rows="3" class="w-full bg-black/50 border border-white/10 rounded-lg p-3 text-white focus:border-brand-primary focus:outline-none" placeholder="Tell the world about yourself..."></textarea>
                    </div>
                    <button type="submit" disabled={saveLoading} class="px-6 py-2 bg-brand-primary text-black font-bold rounded-lg disabled:opacity-50">
                        {saveLoading ? 'Saving...' : 'Save Changes'}
                    </button>
                </form>
            </div>
        {/if}

        <!-- User Tracks -->
        <h2 class="text-2xl font-bold mb-6 text-white border-b border-white/10 pb-4">Uploaded Tracks</h2>
        {#if profile.songs.length === 0}
            <div class="text-center py-12 bg-white/5 rounded-2xl border border-white/5 border-dashed">
                <span class="material-icons text-4xl text-brand-light mb-3">music_off</span>
                <p class="text-brand-light">This user hasn't uploaded any tracks yet.</p>
            </div>
        {:else}
            <div class="space-y-2">
                {#each profile.songs as song, index}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="flex items-center p-3 md:p-4 rounded-xl hover:bg-white/10 transition-colors group cursor-pointer" onclick={() => playSong(song)}>
                        <div class="text-brand-light w-8 text-center font-medium group-hover:hidden">{index + 1}</div>
                        <div class="w-8 text-center text-brand-primary hidden group-hover:block">
                            <span class="material-icons">play_arrow</span>
                        </div>
                        
                        <div class="h-10 w-10 md:h-12 md:w-12 bg-white/10 rounded-md overflow-hidden mr-4 shrink-0 flex items-center justify-center">
                            {#if song.cover_url}
                                <img src={song.cover_url} alt={song.title} class="w-full h-full object-cover">
                            {:else}
                                <span class="material-icons text-white/50">music_note</span>
                            {/if}
                        </div>
                        
                        <div class="flex-1 min-w-0 pr-4">
                            <h4 class="text-white font-bold text-base truncate group-hover:text-brand-primary transition-colors">{song.title}</h4>
                            <p class="text-sm text-brand-light truncate">{song.artist}</p>
                        </div>
                        
                        <button class="hidden md:flex h-10 w-10 rounded-full items-center justify-center text-brand-light hover:text-white transition-colors opacity-0 group-hover:opacity-100">
                            <span class="material-icons text-sm">favorite_border</span>
                        </button>
                    </div>
                {/each}
            </div>
        {/if}
    {/if}
</div>
