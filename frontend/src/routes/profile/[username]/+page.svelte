<script>
  import { onMount } from "svelte";
  import { page } from "$app/stores";
  import Navbar from "$lib/components/Navbar.svelte";
  import ProfileHeader from "$lib/components/ProfileHeader.svelte";
  import PostGrid from "$lib/components/PostGrid.svelte";
  import AuthModal from "$lib/components/AuthModal.svelte";
  import SEO from "$lib/components/SEO.svelte";
  import { getProfile } from "$lib/api/client.js";
  import { get } from "svelte/store";
  import { token } from "$lib/stores/auth.js";

  let profile = $state(null);
  let loading = $state(true);
  let error = $state("");
  let showAuthModal = $state(false);

  onMount(async () => {
    const username = $page.params.username;
    const { data, error: err } = await getProfile(username, get(token));
    if (err) error = err;
    else profile = data;
    loading = false;
  });
</script>

<SEO
  title={profile?.username ?? "Profile"}
  description={profile
    ? `${profile.username}'s photos on One Photo a Day.`
    : "User profile on One Photo a Day."}
  image={profile?.avatar_url ?? "/og-default.png"}
  url="https://yoursite.com/profile/{profile?.username ?? ''}"
  type="profile"
/>

<Navbar onLoginClick={() => (showAuthModal = true)}></Navbar>

<AuthModal open={showAuthModal} onClose={() => (showAuthModal = false)}
></AuthModal>

<main class="min-h-screen bg-background pb-16">
  {#if loading}
    <div class="max-w-5xl mx-auto px-4 pt-10">
      <div class="flex items-center gap-6">
        <div class="w-20 h-20 rounded-[2px] bg-ink-faint animate-pulse"></div>
        <div class="flex flex-col gap-2">
          <div class="w-40 h-6 bg-ink-faint rounded animate-pulse"></div>
          <div class="w-24 h-3 bg-ink-faint rounded animate-pulse"></div>
        </div>
      </div>
    </div>
  {:else if error}
    <div class="max-w-5xl mx-auto px-4 py-12 text-center">
      <p class="font-mono text-sm text-accent">{error}</p>
    </div>
  {:else if profile}
    <ProfileHeader {profile}></ProfileHeader>
    <div class="mt-2 flex flex-col gap-8">
      <PostGrid posts={profile.recent_posts} mode="compact" label="Recent"
      ></PostGrid>
      <PostGrid posts={profile.top_posts} mode="top" label="Top Posts"
      ></PostGrid>
    </div>
  {/if}
</main>
