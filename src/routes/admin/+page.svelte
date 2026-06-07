<script>
    import { onMount } from 'svelte';

    let stats = { total_users: 0, total_songs: 0 };
    
    onMount(async () => {
        // Fetch stats from API
        // const res = await fetch('/api/admin/stats', { headers: { Authorization: `Bearer ${$authStore.token}` } });
        // stats = await res.json();
        stats = { total_users: 1254, total_songs: 8432 }; // Mock data
    });
</script>

<h1 class="text-3xl font-bold mb-8">Platform Overview</h1>

<div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-12">
    <div class="bg-brand-surface p-6 rounded-lg border border-[#282828]">
        <h3 class="text-brand-light font-medium mb-2">Total Users</h3>
        <p class="text-4xl font-bold">{stats.total_users}</p>
    </div>
    <div class="bg-brand-surface p-6 rounded-lg border border-[#282828]">
        <h3 class="text-brand-light font-medium mb-2">Total Songs</h3>
        <p class="text-4xl font-bold">{stats.total_songs}</p>
    </div>
    <div class="bg-brand-surface p-6 rounded-lg border border-[#282828]">
        <h3 class="text-brand-light font-medium mb-2">Storage Used</h3>
        <p class="text-4xl font-bold">142 GB</p>
    </div>
</div>

<div class="bg-brand-surface rounded-lg border border-[#282828] overflow-hidden">
    <div class="p-6 border-b border-[#282828]">
        <h3 class="text-xl font-bold">Recent Reports</h3>
    </div>
    <div class="p-6 text-brand-light flex items-center justify-center py-12">
        No active reports to review.
    </div>
</div>
