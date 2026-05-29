<script>
  import { onMount } from "svelte";
  import Navbar from "$lib/components/Navbar.svelte";
  import PostGrid from "$lib/components/PostGrid.svelte";
  import PostComposer from "$lib/components/PostComposer.svelte";
  import AuthModal from "$lib/components/AuthModal.svelte";
  import SEO from "$lib/components/SEO.svelte";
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
  let activeFilter = $state("all");

  const FILTERS = [
    { key: "all", label: "all" },
    { key: "mine", label: "mine" },
    { key: "liked", label: "top liked" },
  ];

  const postedToday = $derived(
    $currentUser
      ? userPostedToday(posts, $currentUser.id, $currentUser.timezone)
      : false,
  );

  const filteredPosts = $derived(() => {
    if (activeFilter === "mine") {
      return posts.filter((p) => p.user_id === $currentUser?.id);
    }
    if (activeFilter === "liked") {
      return [...posts].sort(
        (a, b) => (b.likes_count ?? 0) - (a.likes_count ?? 0),
      );
    }
    return posts;
  });

  const displayTimezone = $derived($currentUser?.timezone || "Asia/Manila");

  function formatToday(timezone) {
    try {
      return new Intl.DateTimeFormat("en-PH", {
        timeZone: timezone,
        weekday: "long",
        month: "long",
        day: "numeric",
      }).format(new Date());
    } catch {
      return formatToday("Asia/Manila");
    }
  }

  async function loadFeed() {
    const { data, error: err } = await getFeed(get(token));
    console.log(data);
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

      const { data } = await getFeed(get(token));
      if (!data) return;

      const found = data.find((p) => p.id === postId);

      if (found?.image_url) {
        posts = data;
        clearInterval(timer);
      }

      if (attempts >= maxAttempts) {
        clearInterval(timer);
      }
    }, intervalMs);
  }

  function handlePosted(newPost) {
    const postId = newPost.post_id;

    if (newPost.is_public) {
      const placeholder = {
        id: postId,
        image_url: null,
        title: newPost.title ?? "",
        author_username: $currentUser?.username,
        author_avatar: $currentUser?.avatar_url,
        author_timezone: $currentUser?.timezone,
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
  }

  onMount(async () => {
    await loadFeed();
    loading = false;
  });
</script>

<SEO
  title="One Photo a Day"
  description="A minimalist photo-a-day community. One image, 16 colors, every day."
  url="https://yoursite.com"
/>

<Navbar onLoginClick={() => (showAuthModal = true)}></Navbar>

<AuthModal open={showAuthModal} onClose={() => (showAuthModal = false)}
></AuthModal>

<main class="min-h-screen bg-background pb-16">
  <div class="max-w-5xl mx-auto px-4 pt-10 pb-6">
    <h2 class="font-display text-4xl text-ink">
      Today's stream<span class="text-primary">.</span>
    </h2>
    <p class="mt-1 font-mono text-sm text-ink-muted">
      {formatToday(displayTimezone)}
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

    <div class="max-w-5xl mx-auto px-4 mb-4 flex gap-2 flex-wrap">
      {#each FILTERS as filter (filter.key)}
        {#if filter.key !== "mine" || $isLoggedIn}
          <button
            class="font-mono text-xs px-3 py-1.5 rounded-full border transition-colors duration-150
              {activeFilter === filter.key
              ? 'bg-ink text-background border-ink'
              : 'bg-transparent text-ink-muted border-ink-faint hover:border-ink-muted hover:text-ink'}"
            onclick={() => (activeFilter = filter.key)}
          >
            {filter.label}
          </button>
        {/if}
      {/each}
    </div>

    <PostGrid posts={filteredPosts()} mode="recent"></PostGrid>
  {/if}
</main>
