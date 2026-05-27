<script>
  import { currentUser, isLoggedIn } from "$lib/stores/auth.js";
  import { followMap, seedFollow, unfollow } from "$lib/stores/interaction.js";
  import { imageUrl } from "$lib/api/client.js";
  import FollowersModal from "$lib/components/FollowersModal.svelte";

  const { profile } = $props();

  $effect(() => {
    if (!$followMap.has(profile.id)) {
      seedFollow(profile.id, profile.is_following);
    }
  });

  const isFollowing = $derived(
    $followMap.get(profile.id) ?? profile.is_following,
  );
  const isOwnProfile = $derived($currentUser?.username === profile.username);
  const localFollowers = $derived(
    (() => {
      const base = profile.followers_count;
      const apiWas = profile.is_following;
      const nowIs = isFollowing;
      if (apiWas === nowIs) return base;
      return nowIs ? base + 1 : base - 1;
    })(),
  );

  let loading = $state(false);
  let errorMsg = $state("");
  let showFollowers = $state(false);
  let avatarBroken = $state(false);

  $effect(() => {
    profile;
    avatarBroken = false;
  });

  async function handleUnfollow() {
    if (loading) return;
    loading = true;
    errorMsg = "";
    const result = await unfollow(profile.id);
    if (!result.ok) errorMsg = result.error;
    loading = false;
  }
</script>

<section class="w-full max-w-5xl mx-auto px-4 py-8">
  <div class="flex flex-col sm:flex-row items-start sm:items-center gap-6">
    <!-- Avatar -->
    <div class="relative shrink-0">
      {#if profile.avatar_url && !avatarBroken}
        <img
          src={imageUrl(profile.avatar_url)}
          alt="{profile.username}'s avatar"
          class="w-20 h-20 object-cover pixelated pixel-frame rounded-[2px]"
          onerror={() => (avatarBroken = true)}
        />
      {:else}
        <div
          class="w-20 h-20 bg-primary-100 border-2 border-ink shadow-pixel rounded-[2px] flex items-center justify-center font-display text-3xl text-primary"
        >
          {profile.username[0].toUpperCase()}
        </div>
      {/if}
      <span
        class="absolute -bottom-1 -right-1 w-3.5 h-3.5 bg-success border-2 border-background rounded-full"
      ></span>
    </div>

    <!-- Info -->
    <div class="flex-1 min-w-0">
      <h1 class="font-display text-3xl text-ink leading-tight truncate">
        {profile.username}
      </h1>

      <div class="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1">
        <span class="font-mono text-xs text-ink-muted"
          >joined {profile.date_joined}</span
        >
        <span class="font-mono text-xs text-ink-muted">·</span>
        <button
          type="button"
          class="font-mono text-xs hover:underline underline-offset-2 transition"
          onclick={() => (showFollowers = true)}
        >
          <span class="text-ink font-medium">{localFollowers}</span>
          <span class="text-ink-muted ml-1"
            >follower{localFollowers !== 1 ? "s" : ""}</span
          >
        </button>
      </div>

      {#if errorMsg}
        <p class="mt-2 font-mono text-xs text-accent">{errorMsg}</p>
      {/if}
    </div>

    <!-- Follow/Unfollow -->
    {#if $isLoggedIn && !isOwnProfile}
      <div class="shrink-0">
        {#if isFollowing}
          <button
            class="font-sans text-sm font-medium px-5 py-2 rounded-[2px] bg-background text-ink border-2 border-ink shadow-[2px_2px_0_0_#1E293B] hover:shadow-none hover:translate-x-[2px] hover:translate-y-[2px] transition-all duration-150 disabled:opacity-50 flex items-center gap-2"
            disabled={loading}
            onclick={handleUnfollow}
          >
            {#if loading}
              <svg
                class="w-3.5 h-3.5 animate-spin"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  d="M8 2a6 6 0 100 12A6 6 0 008 2z"
                  stroke-dasharray="20"
                  stroke-dashoffset="5"
                />
              </svg>
            {:else}
              <svg
                class="w-3.5 h-3.5"
                viewBox="0 0 14 14"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              >
                <path d="M2 7l3.5 3.5L12 3" />
              </svg>
            {/if}
            Following
          </button>
        {:else}
          <div class="relative group">
            <button
              class="font-sans text-sm font-medium px-5 py-2 rounded-[2px] bg-ink-faint text-ink-muted border-2 border-ink-faint cursor-default"
              disabled
              aria-label="Follow by reacting to a post"
            >
              Follow
            </button>
            <div
              class="absolute right-0 top-full mt-2 w-52 z-10 bg-ink text-white font-sans text-xs leading-snug px-3 py-2 rounded-[2px] shadow-card opacity-0 group-hover:opacity-100 transition-opacity duration-150 pointer-events-none"
            >
              React to any of their posts to follow automatically.
            </div>
          </div>
        {/if}
      </div>
    {/if}
  </div>
</section>

<FollowersModal
  open={showFollowers}
  username={profile.username}
  onClose={() => (showFollowers = false)}
/>
