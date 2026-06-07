<script>
    let searchQuery = $state('');
    let users = $state([
        { username: 'john_doe', avatar_url: 'https://i.pravatar.cc/150?u=1', followers: 120, recent: 'Listening to Starboy' },
        { username: 'jane_smith', avatar_url: 'https://i.pravatar.cc/150?u=2', followers: 450, recent: 'Uploaded a new track' },
        { username: 'alex_music', avatar_url: 'https://i.pravatar.cc/150?u=3', followers: 89, recent: 'Followed 3 users' }
    ]);
</script>

<div class="p-6 md:p-12 pb-32">
    <div class="relative overflow-hidden rounded-3xl bg-gradient-to-r from-brand-primary/20 to-blue-600/20 p-8 md:p-12 mb-10 border border-white/10 backdrop-blur-xl">
        <div class="relative z-10">
            <h1 class="text-3xl md:text-5xl font-black mb-4 tracking-tighter text-white">Social & Discover</h1>
            <p class="text-brand-light text-base md:text-lg max-w-lg mb-8">Find new friends, explore curated networks, and see what the community is vibing to right now.</p>
            
            <div class="max-w-2xl relative group">
                <div class="absolute -inset-0.5 bg-brand-primary/30 rounded-full blur opacity-0 group-hover:opacity-100 transition duration-500"></div>
                <div class="relative flex items-center bg-black/60 border border-white/10 rounded-full overflow-hidden backdrop-blur-md focus-within:border-brand-primary/50 transition-all">
                    <span class="material-icons pl-6 text-brand-light">search</span>
                    <input type="text" bind:value={searchQuery} placeholder="Search for users, artists, or friends..." class="w-full bg-transparent py-4 px-4 text-white placeholder-brand-light focus:outline-none font-medium">
                </div>
            </div>
        </div>
        
        <!-- Decorative bg -->
        <div class="absolute top-0 right-0 w-64 h-64 bg-white/5 rounded-full blur-3xl -translate-y-1/2 translate-x-1/2"></div>
    </div>

    <section>
        <h2 class="text-2xl font-bold mb-6 flex items-center space-x-2">
            <span class="material-icons text-brand-primary">person_add</span>
            <span>Suggested Connects</span>
        </h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {#each users as user}
                <div class="bg-white/5 border border-white/10 p-6 rounded-2xl flex flex-col hover:bg-white/10 transition-all backdrop-blur-sm group shadow-lg">
                    <div class="flex items-center justify-between mb-4">
                        <div class="flex items-center space-x-4">
                            <div class="relative">
                                <img src={user.avatar_url} alt={user.username} class="w-14 h-14 rounded-full object-cover border-2 border-transparent group-hover:border-brand-primary transition-colors">
                                <div class="absolute bottom-0 right-0 w-4 h-4 bg-green-500 border-2 border-black rounded-full"></div>
                            </div>
                            <div>
                                <a href="/profile/{user.username}" class="font-bold text-lg text-white hover:text-brand-primary transition-colors">{user.username}</a>
                                <p class="text-xs text-brand-light uppercase tracking-wider font-semibold">{user.followers} followers</p>
                            </div>
                        </div>
                    </div>
                    <div class="mt-auto pt-4 border-t border-white/10 flex items-center justify-between">
                        <p class="text-sm text-brand-light/80 italic truncate pr-4">{user.recent}</p>
                        <button class="shrink-0 px-5 py-2 bg-white/10 hover:bg-brand-primary hover:text-black border border-white/20 hover:border-brand-primary rounded-full text-sm font-bold transition-all shadow-sm">
                            Follow
                        </button>
                    </div>
                </div>
            {/each}
        </div>
    </section>
</div>
