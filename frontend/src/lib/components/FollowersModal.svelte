<script>
  import { getFollowers, imageUrl } from "$lib/api/client.js";

  const { open = false, username = "", onClose = () => {} } = $props();

  let followers = $state([]);
  let loading = $state(false);
  let errorMsg = $state("");

  $effect(() => {
    if (!open || !username) return;

    loading = true;
    errorMsg = "";
    followers = [];

    getFollowers(username).then(({ data, error }) => {
      loading = false;
      if (error) errorMsg = error;
      else followers = data ?? [];
    });
  });

  function handleBackdrop(e) {
    if (e.target === e.currentTarget) onClose();
  }

  function handleKeydown(e) {
    if (e.key === "Escape") onClose();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
  <!-- svelte-ignore a11y_interactive_supports_focus -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-ink/60 backdrop-blur-sm px-4"
    role="dialog"
    aria-modal="true"
    aria-label="Followers"
    onclick={handleBackdrop}
  >
    <div
      class="w-full max-w-sm bg-surface border-2 border-ink shadow-[4px_4px_0_0_#1E293B] rounded-[2px] overflow-hidden"
    >
      <div
        class="flex items-center justify-between px-4 py-3 border-b-2 border-ink"
      >
        <h2 class="font-mono text-sm font-medium text-ink">
          Followers
          {#if !loading}
            <span class="text-ink-muted">({followers.length})</span>
          {/if}
        </h2>
        <button
          type="button"
          class="w-7 h-7 flex items-center justify-center font-mono text-ink-muted hover:text-ink border border-ink-faint rounded-[2px] hover:border-ink transition"
          onclick={onClose}
          aria-label="Close"
        >
          ×
        </button>
      </div>

      <div class="max-h-80 overflow-y-auto p-2">
        {#if loading}
          <div class="py-8 flex justify-center">
            <svg
              class="w-6 h-6 text-ink-muted animate-spin"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
            >
              <path
                d="M12 3a9 9 0 100 18A9 9 0 0012 3z"
                stroke-dasharray="30"
                stroke-dashoffset="10"
              />
            </svg>
          </div>
        {:else if errorMsg}
          <p class="font-mono text-xs text-accent text-center py-6">
            {errorMsg}
          </p>
        {:else if followers.length === 0}
          <p class="font-mono text-xs text-ink-muted text-center py-6">
            No followers yet.
          </p>
        {:else}
          <ul class="flex flex-col gap-1">
            {#each followers as follower (follower.id)}
              <li>
                <a
                  href="/profile/{follower.username}"
                  class="flex items-center gap-3 px-2 py-2 rounded-[2px] hover:bg-background transition-colors"
                  onclick={onClose}
                >
                  {#if follower.avatar_url}
                    <img
                      src={imageUrl(follower.avatar_url)}
                      alt={follower.username}
                      class="w-9 h-9 rounded-[2px] border-2 border-ink-faint object-cover pixelated shrink-0"
                    />
                  {:else}
                    <span
                      class="w-9 h-9 rounded-[2px] bg-primary-100 border-2 border-ink flex items-center justify-center font-mono text-xs font-medium text-primary-700 shrink-0"
                    >
                      {follower.username[0]?.toUpperCase() ?? "?"}
                    </span>
                  {/if}
                  <span class="font-mono text-sm text-ink truncate">
                    {follower.username}
                  </span>
                </a>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    </div>
  </div>
{/if}
