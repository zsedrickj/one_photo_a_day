<script>
  import { onMount } from "svelte";
  import Navbar from "$lib/components/Navbar.svelte";
  import PostGrid from "$lib/components/PostGrid.svelte";
  import PostComposer from "$lib/components/PostComposer.svelte";
  import AuthModal from "$lib/components/AuthModal.svelte";
  import { isLoggedIn, currentUser } from "$lib/stores/auth.js";
  import { getFeed } from "$lib/api/client.js";
  import { userPostedToday } from "$lib/utils/date.js";
  import { seedReaction } from "$lib/stores/interaction.js";
  import { token } from "$lib/stores/auth.js";
  import { get } from "svelte/store";

  let posts = $state([]);
  let loading = $state(true);
  let error = $state("");
  let showAuthModal = $state(false);

  const postedToday = $derived(
    $currentUser ? userPostedToday(posts, $currentUser.id) : false,
  );

  async function loadFeed() {
    const { data, error: err } = await getFeed(get(token));
    if (err) error = err;
    else {
      error = "";
      posts = data ?? [];
      posts.forEach((post) => {
        if (post.my_reaction) seedReaction(post.id, post.my_reaction);
      });
    }
  }

  function pollUntilImageReady(postId, intervalMs = 4000, maxAttempts = 15) {
    let attempts = 0;
    const timer = setInterval(async () => {
      attempts++;
      console.log(`[poll] attempt ${attempts} for post ${postId}`);

      const { data } = await getFeed(get(token));
      if (!data) return;

      const found = data.find((p) => p.id === postId);
      console.log(`[poll] found in feed:`, found);

      if (found?.image_url) {
        posts = data;
        clearInterval(timer);
      }

      if (attempts >= maxAttempts) {
        console.log(`[poll] max attempts reached, giving up`);
        clearInterval(timer);
      }
    }, intervalMs);
  }

  function handlePosted(newPost) {
    console.log("handlePosted called with:", newPost);

    const postId = newPost.post_id;

    const placeholder = {
      id: postId,
      image_url: null,
      title: "",
      author_username: $currentUser?.username,
      author_avatar: $currentUser?.avatar_url,
      user_id: $currentUser?.id,
      likes_count: 0,
      dislikes_count: 0,
      my_reaction: null,
      is_public: true,
      created_at: new Date().toISOString(),
    };

    posts = [placeholder, ...posts];
    pollUntilImageReady(postId);
  }

  onMount(async () => {
    await loadFeed();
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
    {#if $isLoggedIn}
      <div class="max-w-5xl mx-auto px-4 mb-6">
        <PostComposer
          {postedToday}
          onPosted={handlePosted}
          onLoginRequired={() => (showAuthModal = true)}
        />
      </div>
    {/if}
    <PostGrid {posts} mode="recent"></PostGrid>
  {/if}
</main>
