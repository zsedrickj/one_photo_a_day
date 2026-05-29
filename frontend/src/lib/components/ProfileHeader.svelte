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
  let showAvatar = $state(false);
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

  function openAvatar() {
    if (profile.avatar_url && !avatarBroken) {
      showAvatar = true;
    }
  }
</script>

<section class="w-full max-w-5xl mx-auto px-4 py-8">
  <div class="flex flex-col sm:flex-row items-start sm:items-center gap-6">
    <!-- AVATAR (CLICKABLE) -->
    <div class="relative shrink-0">
      {#if profile.avatar_url && !avatarBroken}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
        <img
          src={imageUrl(profile.avatar_url)}
          alt="{profile.username}'s avatar"
          class="w-20 h-20 object-cover pixelated pixel-frame rounded-[2px] cursor-pointer hover:opacity-90 transition"
          onerror={() => (avatarBroken = true)}
          onclick={openAvatar}
        />
      {:else}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
          class="w-20 h-20 bg-primary-100 border-2 border-ink shadow-pixel rounded-[2px] flex items-center justify-center font-display text-3xl text-primary cursor-pointer"
          onclick={openAvatar}
        >
          {profile.username[0].toUpperCase()}
        </div>
      {/if}

      <!-- status dot -->
      <span
        class="absolute -bottom-1 -right-1 w-3.5 h-3.5 bg-success border-2 border-background rounded-full"
      ></span>
    </div>

    <!-- INFO -->
    <div class="flex-1 min-w-0">
      <h1 class="font-display text-3xl text-ink leading-tight truncate">
        {profile.username}
      </h1>

      <div class="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1">
        <span class="font-mono text-xs text-ink-muted">
          joined {profile.date_joined}
        </span>

        <span class="font-mono text-xs text-ink-muted">·</span>

        <button
          type="button"
          class="font-mono text-xs hover:underline underline-offset-2 transition"
          onclick={() => (showFollowers = true)}
        >
          <span class="text-ink font-medium">{localFollowers}</span>
          <span class="text-ink-muted ml-1">
            follower{localFollowers !== 1 ? "s" : ""}
          </span>
        </button>
      </div>

      {#if errorMsg}
        <p class="mt-2 font-mono text-xs text-accent">{errorMsg}</p>
      {/if}
    </div>

    <!-- FOLLOW BUTTON -->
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
          <button
            class="font-sans text-sm font-medium px-5 py-2 rounded-[2px] bg-ink-faint text-ink-muted border-2 border-ink-faint cursor-default"
            disabled
          >
            Follow
          </button>
        {/if}
      </div>
    {/if}
  </div>
</section>

<!-- AVATAR MODAL -->
{#if showAvatar}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="fixed inset-0 z-50 bg-black/80 flex items-center justify-center"
    onclick={() => (showAvatar = false)}
  >
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <img
      src={imageUrl(profile.avatar_url)}
      alt="Avatar preview"
      class="max-w-[90vw] max-h-[90vh] object-contain rounded-[6px] border-2 border-white shadow-2xl"
      onclick={(e) => e.stopPropagation()}
    />

    <button
      class="absolute top-4 right-4 text-white text-2xl font-bold"
      onclick={() => (showAvatar = false)}
    >
      ✕
    </button>
  </div>
{/if}

<!-- FOLLOWERS MODAL -->
<FollowersModal
  open={showFollowers}
  username={profile.username}
  onClose={() => (showFollowers = false)}
/>
