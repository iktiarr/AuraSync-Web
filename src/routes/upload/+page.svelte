<script>
    import { authStore } from '$lib/stores/authStore';
    import { goto } from '$app/navigation';

    let file = $state(null);
    let title = $state('');
    let artist = $state('');
    let uploading = $state(false);
    let error = $state('');
    let progress = $state(0);

    function handleFileSelect(e) {
        if (e.target.files && e.target.files[0]) {
            file = e.target.files[0];
            // Auto-fill title from filename
            title = file.name.replace(/\.[^/.]+$/, "");
            if (!artist) {
                artist = $authStore.user?.username || 'Unknown Artist';
            }
        }
    }

    async function handleUpload(e) {
        e.preventDefault();
        if (!file) {
            error = "Please select an audio file first.";
            return;
        }

        uploading = true;
        error = '';
        progress = 10;

        try {
            const formData = new FormData();
            formData.append('file', file);
            formData.append('title', title || 'Unknown Title');
            formData.append('artist', artist || $authStore.user?.username || 'Unknown Artist');

            progress = 50;

            const res = await fetch('/api/songs/upload', {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${$authStore.token}`
                },
                body: formData
            });

            if (!res.ok) {
                const errText = await res.text();
                throw new Error(errText || "Failed to upload file");
            }

            progress = 100;
            goto(`/profile/${$authStore.user?.username}`);

        } catch (err) {
            error = err.message;
        } finally {
            uploading = false;
        }
    }
</script>

<div class="p-6 md:p-12 pb-32 max-w-3xl mx-auto min-h-screen pt-20 md:pt-12">
    <div class="w-full bg-white/5 backdrop-blur-xl border border-white/10 p-6 md:p-12 rounded-3xl shadow-2xl relative group">
        
        <!-- Decorative blur behind the card -->
        <div class="absolute -top-24 -right-24 w-64 h-64 bg-brand-primary/20 rounded-full blur-[80px] pointer-events-none group-hover:bg-brand-primary/30 transition-colors"></div>
        <div class="absolute -bottom-24 -left-24 w-64 h-64 bg-blue-500/20 rounded-full blur-[80px] pointer-events-none group-hover:bg-blue-500/30 transition-colors"></div>

        <div class="relative z-10 text-center">
            <div class="inline-flex items-center justify-center w-20 h-20 bg-white/10 rounded-2xl border border-white/10 mb-6 shadow-xl backdrop-blur-md">
                <span class="material-icons text-4xl text-brand-primary">cloud_upload</span>
            </div>
            <h1 class="text-3xl md:text-5xl font-extrabold mb-4 text-transparent bg-clip-text bg-gradient-to-r from-white to-brand-light">Upload Audio</h1>
            <p class="text-brand-light text-sm md:text-base mb-10 max-w-md mx-auto">Select a local audio file to upload it directly to your AuraSync library.</p>
            
            {#if error}
                <div class="bg-red-500/20 border border-red-500/50 text-red-200 p-4 rounded-xl mb-6 text-sm text-center font-medium backdrop-blur-md">
                    {error}
                </div>
            {/if}

            <form onsubmit={handleUpload} class="w-full text-left space-y-5">
                <div class="relative group cursor-pointer">
                    <!-- Custom file input design -->
                    <input type="file" id="audiofile" accept="audio/*" onchange={handleFileSelect} class="absolute inset-0 w-full h-full opacity-0 cursor-pointer z-20" disabled={uploading}>
                    
                    <div class="flex items-center justify-center border-2 border-dashed {file ? 'border-brand-primary bg-brand-primary/10' : 'border-white/20 bg-black/40'} rounded-2xl p-8 transition-all group-hover:border-brand-primary/50 group-hover:bg-white/5 backdrop-blur-sm relative z-10">
                        <div class="text-center pointer-events-none">
                            <span class="material-icons text-4xl {file ? 'text-brand-primary' : 'text-brand-light'} mb-2">library_music</span>
                            <p class="text-white font-medium text-lg">
                                {file ? file.name : 'Click or Drag audio file here'}
                            </p>
                            {#if file}
                                <p class="text-brand-primary text-sm font-bold mt-1">File Selected!</p>
                            {:else}
                                <p class="text-brand-light text-sm mt-1">Supports MP3, WAV, FLAC, etc.</p>
                            {/if}
                        </div>
                    </div>
                </div>

                {#if file}
                    <div class="animate-in slide-in-from-top-4 fade-in duration-300 space-y-4">
                        <div>
                            <label class="block text-sm font-semibold text-brand-light mb-2">Track Title</label>
                            <input type="text" bind:value={title} required class="w-full bg-black/50 border border-white/10 rounded-xl px-4 py-3 text-white focus:outline-none focus:border-brand-primary transition-all shadow-inner backdrop-blur-sm" placeholder="Song title">
                        </div>
                        <div>
                            <label class="block text-sm font-semibold text-brand-light mb-2">Artist Name</label>
                            <input type="text" bind:value={artist} required class="w-full bg-black/50 border border-white/10 rounded-xl px-4 py-3 text-white focus:outline-none focus:border-brand-primary transition-all shadow-inner backdrop-blur-sm" placeholder="Artist name">
                        </div>

                        {#if uploading}
                            <div class="w-full bg-black/50 rounded-full h-2.5 mb-4 overflow-hidden border border-white/10">
                                <div class="bg-brand-primary h-2.5 rounded-full transition-all duration-300" style="width: {progress}%"></div>
                            </div>
                        {/if}

                        <button type="submit" disabled={uploading} class="w-full bg-brand-primary hover:bg-[#1ed760] text-black font-bold text-lg py-4 rounded-xl transition-all shadow-[0_0_20px_rgba(29,185,84,0.3)] hover:scale-[1.02] disabled:opacity-50 disabled:hover:scale-100 mt-2">
                            {uploading ? 'Uploading...' : 'Publish Track'}
                        </button>
                    </div>
                {/if}
            </form>
        </div>
    </div>
</div>
