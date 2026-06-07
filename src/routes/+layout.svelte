<script>
    import '../app.css';
    import { onMount } from 'svelte';
    import { authStore } from '$lib/stores/authStore';
    import { playerStore } from '$lib/stores/playerStore';
    import { page } from '$app/stores';

    let { children } = $props();

    let sidebarOpen = $state(false);
    let sidebarCollapsed = $state(false);

    // Audio Player State
    let audioElement = $state(null);
    let currentTime = $state(0);
    let duration = $state(0);

    function toggleMobileSidebar() {
        sidebarOpen = !sidebarOpen;
    }

    function toggleDesktopSidebar() {
        sidebarCollapsed = !sidebarCollapsed;
    }

    // Close mobile sidebar on route change
    $effect(() => {
        $page.url.pathname;
        sidebarOpen = false;
    });

    onMount(() => {
        authStore.init();
    });

    let currentPlayingId = $state(null);

    // Reactive effect to control audio playback
    $effect(() => {
        if (audioElement && $playerStore.currentSong) {
            // Only update src if the song actually changed
            if (currentPlayingId !== $playerStore.currentSong.id) {
                audioElement.src = $playerStore.currentSong.audio_url;
                currentPlayingId = $playerStore.currentSong.id;
            }
            
            if ($playerStore.isPlaying) {
                audioElement.play().catch(e => console.error("Playback failed:", e));
            } else {
                audioElement.pause();
            }
            audioElement.volume = $playerStore.volume;
        }
    });

    function handleSeek(e) {
        if (audioElement && duration) {
            const rect = e.currentTarget.getBoundingClientRect();
            const pos = (e.clientX - rect.left) / rect.width;
            audioElement.currentTime = pos * duration;
        }
    }

    function handleVolumeChange(e) {
        const rect = e.currentTarget.getBoundingClientRect();
        const pos = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
        playerStore.setVolume(pos);
    }

    function formatTime(seconds) {
        if (!seconds || isNaN(seconds)) return "0:00";
        const m = Math.floor(seconds / 60);
        const s = Math.floor(seconds % 60);
        return `${m}:${s < 10 ? '0' : ''}${s}`;
    }
</script>

<div class="h-screen w-full flex flex-col md:flex-row bg-brand-dark overflow-hidden relative">
    
    {#if $authStore.isAuthenticated}
        <!-- Mobile Header -->
        <header class="md:hidden w-full h-16 bg-black/60 backdrop-blur-xl border-b border-white/10 flex items-center justify-between px-4 z-30 shrink-0">
            <button onclick={toggleMobileSidebar} class="text-brand-light hover:text-white transition-colors p-2">
                <span class="material-icons text-2xl">menu</span>
            </button>
            <div class="text-brand-primary text-xl font-extrabold tracking-tight">AuraSync</div>
            <div class="w-10"></div> <!-- Spacer for center alignment -->
        </header>

        <!-- Mobile Sidebar Overlay -->
        {#if sidebarOpen}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="md:hidden fixed inset-0 bg-black/80 backdrop-blur-sm z-40 transition-opacity" onclick={toggleMobileSidebar}></div>
        {/if}

        <!-- Mobile Drawer (Slide in from left) -->
        <nav class="md:hidden fixed top-0 left-0 h-full w-72 bg-[#121212]/95 backdrop-blur-xl border-r border-white/10 p-6 flex flex-col space-y-4 z-50 transform transition-transform duration-300 shadow-2xl {sidebarOpen ? 'translate-x-0' : '-translate-x-full'}">
            <div class="flex justify-between items-center mb-8">
                <div class="text-brand-primary text-2xl font-extrabold tracking-tighter">AuraSync</div>
                <button onclick={toggleMobileSidebar} class="text-brand-light hover:text-white bg-white/5 rounded-full p-2">
                    <span class="material-icons">close</span>
                </button>
            </div>
            
            <a href="/" class="text-brand-light hover:text-white transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/' ? 'text-white bg-white/10' : ''}">
                <span class="material-icons text-xl">home</span>
                <span>Home</span>
            </a>
            <a href="/social" class="text-brand-light hover:text-white transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/social' ? 'text-white bg-white/10' : ''}">
                <span class="material-icons text-xl">explore</span>
                <span>Discover</span>
            </a>
            <a href="/library" class="text-brand-light hover:text-white transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/library' ? 'text-white bg-white/10' : ''}">
                <span class="material-icons text-xl">library_music</span>
                <span>My Library</span>
            </a>
            <a href="/upload" class="text-brand-light hover:text-white transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/upload' ? 'text-white bg-white/10' : ''}">
                <span class="material-icons text-xl">cloud_upload</span>
                <span>Import Audio</span>
            </a>
            
            <div class="mt-auto pt-4 border-t border-white/10">
                <a href="/profile/{$authStore.user?.username}" class="text-brand-light hover:text-white transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 {$page.url.pathname.startsWith('/profile') ? 'text-white bg-white/10' : ''}">
                    <span class="material-icons text-xl">person</span>
                    <span>Profile</span>
                </a>
                {#if $authStore.user?.role === 'admin'}
                    <a href="/admin" class="text-brand-primary hover:text-brand-light transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 mt-2">
                        <span class="material-icons text-xl">admin_panel_settings</span>
                        <span>Admin</span>
                    </a>
                {/if}
                <button class="text-brand-light hover:text-red-400 transition-all font-medium flex items-center space-x-4 p-3 rounded-xl hover:bg-white/5 mt-2 w-full" onclick={() => { toggleMobileSidebar(); authStore.logout(); }}>
                    <span class="material-icons text-xl">logout</span>
                    <span>Logout</span>
                </button>
            </div>
        </nav>

        <!-- Desktop Sidebar Navigation -->
        <nav class="hidden md:flex {sidebarCollapsed ? 'w-20' : 'w-64'} shrink-0 bg-black/40 backdrop-blur-xl border-r border-white/5 flex-col py-6 px-4 space-y-2 z-40 transition-all duration-300 relative">
            
            <div class="flex items-center {sidebarCollapsed ? 'justify-center' : 'justify-between px-2'} mb-8 h-10">
                {#if !sidebarCollapsed}
                    <div class="text-brand-primary text-3xl font-extrabold tracking-tighter whitespace-nowrap overflow-hidden">
                        AuraSync
                    </div>
                {/if}
                <button onclick={toggleDesktopSidebar} class="text-brand-light hover:text-white rounded-full p-2 hover:bg-white/10 transition-all shrink-0">
                    <span class="material-icons">{sidebarCollapsed ? 'menu' : 'chevron_left'}</span>
                </button>
            </div>

            <a href="/" title="Home" class="text-brand-light hover:text-white transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/' ? 'text-white bg-white/10 shadow-sm' : ''}">
                <span class="material-icons">home</span>
                {#if !sidebarCollapsed}<span class="whitespace-nowrap">Home</span>{/if}
            </a>
            <a href="/social" title="Discover" class="text-brand-light hover:text-white transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/social' ? 'text-white bg-white/10 shadow-sm' : ''}">
                <span class="material-icons">explore</span>
                {#if !sidebarCollapsed}<span class="whitespace-nowrap">Discover</span>{/if}
            </a>
            <a href="/library" title="My Library" class="text-brand-light hover:text-white transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/library' ? 'text-white bg-white/10 shadow-sm' : ''}">
                <span class="material-icons">library_music</span>
                {#if !sidebarCollapsed}<span class="whitespace-nowrap">Library</span>{/if}
            </a>
            <a href="/upload" title="Import" class="text-brand-light hover:text-white transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5 {$page.url.pathname === '/upload' ? 'text-white bg-white/10 shadow-sm' : ''}">
                <span class="material-icons">cloud_upload</span>
                {#if !sidebarCollapsed}<span class="whitespace-nowrap">Import</span>{/if}
            </a>
            
            <div class="mt-auto pt-4 border-t border-white/10 space-y-2">
                <a href="/profile/{$authStore.user?.username}" title="Profile" class="text-brand-light hover:text-white transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5 {$page.url.pathname.startsWith('/profile') ? 'text-white bg-white/10 shadow-sm' : ''}">
                    <span class="material-icons">person</span>
                    {#if !sidebarCollapsed}<span class="whitespace-nowrap">Profile</span>{/if}
                </a>
                {#if $authStore.user?.role === 'admin'}
                    <a href="/admin" title="Admin" class="text-brand-primary hover:text-white transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5">
                        <span class="material-icons">admin_panel_settings</span>
                        {#if !sidebarCollapsed}<span class="whitespace-nowrap">Admin</span>{/if}
                    </a>
                {/if}
                <button title="Logout" class="text-brand-light hover:text-red-400 transition-all font-medium flex items-center {sidebarCollapsed ? 'justify-center' : 'space-x-3 px-3'} py-3 rounded-xl hover:bg-white/5 w-full" onclick={() => authStore.logout()}>
                    <span class="material-icons">logout</span>
                    {#if !sidebarCollapsed}<span class="whitespace-nowrap">Logout</span>{/if}
                </button>
            </div>
        </nav>
    {/if}

    <!-- Main Content Area -->
    <main class="flex-1 overflow-y-auto {$authStore.isAuthenticated ? 'pb-24 md:pb-28' : ''} bg-gradient-to-br from-[#1a1a1a] to-black relative">
        {@render children()}
    </main>

    {#if $authStore.isAuthenticated}
        <audio 
            bind:this={audioElement}
            bind:currentTime={currentTime}
            bind:duration={duration}
            onended={() => playerStore.next()}
            onplay={() => { if (!$playerStore.isPlaying) playerStore.toggle(); }}
            onpause={() => { if ($playerStore.isPlaying) playerStore.toggle(); }}
            preload="auto"
            class="hidden"
        ></audio>

        <!-- Persistent Bottom Player (Glassmorphism) -->
        <div class="fixed bottom-0 left-0 w-full md:w-auto md:right-0 {sidebarCollapsed ? 'md:left-20' : 'md:left-64'} h-24 md:h-28 bg-black/70 backdrop-blur-2xl border-t border-white/10 flex items-center justify-between px-4 md:px-8 z-40 transition-all duration-300 shadow-[0_-10px_30px_rgba(0,0,0,0.5)]">
            <div class="w-1/3 md:w-1/3 flex items-center space-x-4">
                <div class="h-14 w-14 md:h-16 md:w-16 bg-white/5 rounded-xl overflow-hidden flex items-center justify-center shadow-lg border border-white/10 shrink-0">
                    {#if $playerStore.currentSong?.cover_url}
                        <img src={$playerStore.currentSong.cover_url} alt="Cover" class="w-full h-full object-cover">
                    {:else}
                        <span class="material-icons text-white/40">music_note</span>
                    {/if}
                </div>
                <div class="hidden sm:block overflow-hidden">
                    <h4 class="text-white text-base font-bold truncate">{$playerStore.currentSong?.title || 'Not Playing'}</h4>
                    <p class="text-brand-light text-sm truncate">{$playerStore.currentSong?.artist || '--'}</p>
                </div>
            </div>
            
            <div class="flex-1 flex flex-col items-center justify-center max-w-2xl px-2">
                <!-- Player Controls -->
                <div class="flex items-center space-x-6 md:space-x-8">
                    <button class="text-brand-light hover:text-white transition-colors" onclick={() => playerStore.prev()}><span class="material-icons text-2xl md:text-3xl">skip_previous</span></button>
                    <button class="h-14 w-14 md:h-16 md:w-16 rounded-full bg-brand-primary hover:bg-[#1ed760] text-black flex items-center justify-center hover:scale-105 transition-transform shadow-[0_0_20px_rgba(29,185,84,0.3)]" onclick={() => playerStore.toggle()} disabled={!$playerStore.currentSong}>
                        <span class="material-icons text-3xl md:text-4xl">{$playerStore.isPlaying ? 'pause' : 'play_arrow'}</span>
                    </button>
                    <button class="text-brand-light hover:text-white transition-colors" onclick={() => playerStore.next()}><span class="material-icons text-2xl md:text-3xl">skip_next</span></button>
                </div>
                <!-- Progress Bar -->
                <div class="hidden md:flex w-full items-center space-x-4 mt-3 text-xs text-brand-light font-medium">
                    <span class="w-10 text-right">{formatTime(currentTime)}</span>
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="h-1.5 flex-1 bg-white/20 rounded-full overflow-hidden group hover:h-2.5 transition-all cursor-pointer relative" onclick={handleSeek}>
                        <div class="h-full bg-brand-primary rounded-full relative pointer-events-none" style="width: {duration ? (currentTime / duration) * 100 : 0}%">
                            <div class="absolute right-0 top-1/2 -translate-y-1/2 w-3 h-3 bg-white rounded-full opacity-0 group-hover:opacity-100 shadow"></div>
                        </div>
                    </div>
                    <span class="w-10">{formatTime(duration)}</span>
                </div>
            </div>
            
            <div class="w-1/3 flex justify-end">
                <!-- Volume (Desktop only) -->
                <div class="hidden md:flex items-center space-x-3 w-32 lg:w-40">
                    <span class="material-icons text-brand-light text-xl">{$playerStore.volume === 0 ? 'volume_off' : 'volume_up'}</span>
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="h-1.5 flex-1 bg-white/20 rounded-full cursor-pointer group hover:h-2.5 transition-all relative" onclick={handleVolumeChange}>
                        <div class="h-full bg-white group-hover:bg-brand-primary rounded-full relative pointer-events-none" style="width: {$playerStore.volume * 100}%">
                            <div class="absolute right-0 top-1/2 -translate-y-1/2 w-3 h-3 bg-white rounded-full opacity-0 group-hover:opacity-100 shadow"></div>
                        </div>
                    </div>
                </div>
                <!-- Mobile right control placeholder -->
                <button class="md:hidden text-brand-light">
                    <span class="material-icons">queue_music</span>
                </button>
            </div>
        </div>
    {/if}
</div>

<svelte:head>
    <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
</svelte:head>
