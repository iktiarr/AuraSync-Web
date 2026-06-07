<script>
    import { authStore } from '$lib/stores/authStore';
    import { goto } from '$app/navigation';

    let username = $state('');
    let email = $state('');
    let password = $state('');
    let error = $state('');
    let loading = $state(false);

    async function handleRegister(e) {
        e.preventDefault();
        error = '';
        loading = true;
        try {
            const res = await fetch('/api/auth/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, email, password })
            });

            if (!res.ok) {
                const text = await res.text();
                throw new Error(text || 'Registration failed');
            }

            // Do not auto-login. Redirect to login page instead.
            goto('/login');
        } catch (err) {
            error = err.message;
        } finally {
            loading = false;
        }
    }
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-brand-dark relative overflow-hidden">
    <!-- Decorative abstract background -->
    <div class="absolute top-1/4 -right-32 w-96 h-96 bg-brand-primary/20 rounded-full blur-[100px] pointer-events-none mix-blend-screen"></div>
    <div class="absolute bottom-1/4 -left-32 w-96 h-96 bg-blue-500/20 rounded-full blur-[100px] pointer-events-none mix-blend-screen"></div>

    <div class="w-full max-w-md bg-white/5 backdrop-blur-2xl border border-white/10 p-8 md:p-12 rounded-[2rem] shadow-2xl relative z-10">
        <div class="text-center mb-10">
            <h1 class="text-3xl md:text-4xl font-extrabold text-white mb-2 tracking-tight">Create Account</h1>
            <p class="text-brand-light">Join the AuraSync community</p>
        </div>

        {#if error}
            <div class="bg-red-500/20 border border-red-500/50 text-red-200 p-4 rounded-xl mb-6 text-sm text-center font-medium backdrop-blur-md">
                {error}
            </div>
        {/if}

        <form onsubmit={handleRegister} class="space-y-6">
            <div>
                <label for="username" class="block text-sm font-semibold text-brand-light mb-2">Username</label>
                <input type="text" id="username" bind:value={username} required class="w-full bg-black/40 border border-white/10 rounded-xl px-4 py-4 text-white placeholder-white/30 focus:outline-none focus:border-brand-primary focus:ring-1 focus:ring-brand-primary transition-all shadow-inner backdrop-blur-sm" placeholder="Choose a username">
            </div>

            <div>
                <label for="email" class="block text-sm font-semibold text-brand-light mb-2">Email Address</label>
                <input type="email" id="email" bind:value={email} required class="w-full bg-black/40 border border-white/10 rounded-xl px-4 py-4 text-white placeholder-white/30 focus:outline-none focus:border-brand-primary focus:ring-1 focus:ring-brand-primary transition-all shadow-inner backdrop-blur-sm" placeholder="name@example.com">
            </div>

            <div>
                <label for="password" class="block text-sm font-semibold text-brand-light mb-2">Password</label>
                <input type="password" id="password" bind:value={password} required class="w-full bg-black/40 border border-white/10 rounded-xl px-4 py-4 text-white placeholder-white/30 focus:outline-none focus:border-brand-primary focus:ring-1 focus:ring-brand-primary transition-all shadow-inner backdrop-blur-sm" placeholder="Create a strong password">
            </div>

            <button type="submit" disabled={loading} class="w-full bg-brand-primary hover:bg-[#1ed760] text-black font-bold text-lg py-4 rounded-xl transition-all shadow-[0_0_20px_rgba(29,185,84,0.3)] hover:shadow-[0_0_30px_rgba(29,185,84,0.5)] hover:scale-[1.02] disabled:opacity-50 disabled:hover:scale-100 disabled:cursor-not-allowed mt-4">
                {loading ? 'Creating account...' : 'Sign Up'}
            </button>
        </form>

        <div class="mt-8 text-center text-sm text-brand-light font-medium">
            Already have an account? 
            <a href="/login" class="text-brand-primary hover:text-white transition-colors hover:underline">Log in here</a>
        </div>
    </div>
</div>
