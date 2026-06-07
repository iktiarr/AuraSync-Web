<script>
    import { authStore } from '$lib/stores/authStore';
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';

    onMount(() => {
        authStore.init();
        if (!$authStore.isAuthenticated || $authStore.user?.role !== 'admin') {
            goto('/');
        }
    });
</script>

<div class="min-h-screen bg-black text-white flex">
    <!-- Admin Sidebar -->
    <aside class="w-64 bg-brand-surface border-r border-[#282828] p-6 flex flex-col">
        <h2 class="text-xl font-bold mb-8 text-brand-primary">Admin Dashboard</h2>
        <nav class="space-y-4">
            <a href="/admin" class="flex items-center space-x-3 text-brand-light hover:text-white transition-colors">
                <span class="material-icons">dashboard</span>
                <span>Overview</span>
            </a>
            <a href="/" class="flex items-center space-x-3 text-brand-light hover:text-white transition-colors mt-auto pt-8">
                <span class="material-icons">arrow_back</span>
                <span>Back to App</span>
            </a>
        </nav>
    </aside>

    <!-- Admin Content -->
    <main class="flex-1 p-8 overflow-y-auto">
        <slot />
    </main>
</div>
