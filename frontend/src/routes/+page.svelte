<script>
  import { onMount } from "svelte";
  import Navbar from "$lib/components/Navbar.svelte";
  import PostGrid from "$lib/components/PostGrid.svelte";
  import AuthModal from "$lib/components/AuthModal.svelte";
  import { getFeed } from "$lib/api/client.js";

  let posts = $state([]);
  let loading = $state(true);
  let error = $state("");
  let showAuthModal = $state(false);

  onMount(async () => {
    const { data, error: err } = await getFeed();
    if (err) error = err;
    else posts = data ?? [];
    loading = false;
  });
</script>

<svelte:head>
  <title>One Photo a Day</title>
  <meta
    name="description"
    content="A minimalist photo-a-day community. One image, 16 colors, every day."
  />
</svelte:head>

<Navbar onLoginClick={() => (showAuthModal = true)}></Navbar>

<AuthModal open={showAuthModal} onClose={() => (showAuthModal = false)}
></AuthModal>

<main class="min-h-screen bg-background pb-16">
  <div class="max-w-5xl mx-auto px-4 pt-10 pb-6">
    <h2 class="font-display text-4xl text-ink">
      Today's stream<span class="text-primary">.</span>
    </h2>
    <p class="mt-1 font-mono text-sm text-ink-muted">
      {new Intl.DateTimeFormat("en-PH", {
        weekday: "long",
        month: "long",
        day: "numeric",
      }).format(new Date())}
    </p>
  </div>

  {#if loading}
    <div class="max-w-5xl mx-auto px-4 grid grid-cols-1 md:grid-cols-2 gap-4">
      {#each Array(4) as _, i (i)}
        <div
          class="aspect-square bg-ink-faint/30 border-2 border-ink-faint rounded-[2px] animate-pulse"
        ></div>
      {/each}
    </div>
  {:else if error}
    <div class="max-w-5xl mx-auto px-4 py-12 text-center">
      <p class="font-mono text-sm text-accent">{error}</p>
      <button
        class="mt-4 font-mono text-xs text-ink-muted underline underline-offset-2"
        onclick={() => location.reload()}
      >
        retry
      </button>
    </div>
  {:else}
    <PostGrid {posts} mode="recent"></PostGrid>
  {/if}
</main>
