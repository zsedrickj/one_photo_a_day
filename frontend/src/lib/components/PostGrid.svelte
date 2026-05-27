<script>
  import { isLoggedIn, currentUser } from "$lib/stores/auth.js";
  import { reactionMap, react } from "$lib/stores/interaction.js";
  import { imageUrl } from "$lib/api/client.js";

  let { posts: postsProp = [], mode = "recent", label = "" } = $props();

  let posts = $state(postsProp);

  $effect(() => {
    posts = postsProp ?? [];
  });

  const isCompact = $derived(mode === "top" || mode === "compact");

  let reactingId = $state(null);
  let errorMap = $state({});

  async function handleReact(postId, isLike) {
    if (!$isLoggedIn || reactingId === postId) return;

    reactingId = postId;
    errorMap = { ...errorMap, [postId]: "" };

    const postIndex = posts.findIndex((p) => p.id === postId);
    if (postIndex === -1) return;

    const post = posts[postIndex];

    // IMPORTANT: use LOCAL UI state, NOT reactionMap (fix stale bug)
    const current = post.my_reaction ?? null;

    let likes = post.likes_count;
    let dislikes = post.dislikes_count;

    // STEP 1: remove old reaction
    if (current === "like") likes--;
    if (current === "dislike") dislikes--;

    let newReaction = current;

    // STEP 2: toggle logic
    if (current === (isLike ? "like" : "dislike")) {
      // toggle OFF
      newReaction = null;
    } else {
      // switch or new reaction
      newReaction = isLike ? "like" : "dislike";

      if (isLike) likes++;
      else dislikes++;
    }

    // STEP 3: update UI immediately (OPTIMISTIC UPDATE)
    posts[postIndex] = {
      ...post,
      likes_count: Math.max(0, likes),
      dislikes_count: Math.max(0, dislikes),
      my_reaction: newReaction,
    };

    posts = [...posts];

    // STEP 4: backend sync
    const result = await react(postId, isLike, post.user_id);

    if (!result.ok) {
      errorMap = { ...errorMap, [postId]: result.error };
    }

    reactingId = null;
  }

  const gridClass = $derived(
    isCompact
      ? "grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-2"
      : "grid grid-cols-1 md:grid-cols-2 gap-4",
  );

  function formatDate(iso) {
    if (!iso) return "";
    return new Intl.DateTimeFormat("en-PH", {
      month: "short",
      day: "numeric",
      year: "numeric",
    }).format(new Date(iso));
  }
</script>

{#if label}
  <div class="max-w-5xl mx-auto px-4 mb-3 flex items-center gap-3">
    <h2 class="font-mono text-xs uppercase tracking-widest text-ink-muted">
      {label}
    </h2>
    <div class="flex-1 h-px bg-ink-faint"></div>
  </div>
{/if}

<div class="max-w-5xl mx-auto px-4">
  {#if posts.length === 0}
    <p class="font-mono text-sm text-ink-muted py-8 text-center">
      No posts yet.
    </p>
  {:else}
    <div class={gridClass}>
      {#each posts as post (post.id)}
        {@const myReaction =
          $reactionMap.get(post.id) ?? post.my_reaction ?? null}
        {@const isLoading = reactingId === post.id}
        {@const imgSrc = imageUrl(post.image_url)}
        {@const isOwnPost =
          $currentUser != null && post.user_id === $currentUser.id}

        <article
          class="group relative bg-surface border-2 border-ink rounded-[2px] shadow-card hover:shadow-card-hover hover:-translate-y-px transition-all duration-200 overflow-hidden flex flex-col"
        >
          <!-- Image -->
          <div class="relative aspect-square bg-ink-faint overflow-hidden">
            {#if imgSrc}
              <img
                src={imgSrc}
                alt={post.title || "Photo"}
                class="w-full h-full object-cover pixelated transition-transform duration-300 group-hover:scale-[1.02]"
                loading="lazy"
              />
            {:else}
              <div
                class="w-full h-full flex flex-col items-center justify-center gap-2"
              >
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
                <span class="font-mono text-[10px] text-ink-muted"
                  >processing…</span
                >
              </div>
            {/if}

            {#if !post.is_public}
              <span
                class="absolute top-2 left-2 bg-ink text-white font-mono text-[9px] uppercase tracking-widest px-1.5 py-0.5 rounded-[2px]"
              >
                private
              </span>
            {/if}
          </div>

          <!-- Card body — hidden in top mode -->
          {#if !isCompact}
            <div class="flex flex-col flex-1 p-3 gap-2">
              {#if post.title}
                <p class="font-sans text-sm text-ink leading-snug line-clamp-2">
                  {post.title}
                </p>
              {/if}

              {#if post.author_username}
                <a
                  href="/profile/{post.author_username}"
                  class="flex items-center gap-1.5 w-fit group/author"
                >
                  {#if post.author_avatar}
                    <img
                      src={imageUrl(post.author_avatar)}
                      alt={post.author_username}
                      class="w-5 h-5 rounded-[2px] pixelated border border-ink-faint object-cover"
                    />
                  {/if}
                  <span
                    class="font-mono text-xs text-ink-muted group-hover/author:text-primary transition-colors"
                  >
                    {post.author_username}
                  </span>
                </a>
              {/if}

              <div class="flex items-center justify-between mt-auto pt-1">
                <span class="font-mono text-[10px] text-ink-muted"
                  >{formatDate(post.created_at)}</span
                >

                {#if !isOwnPost}
                  <div class="flex items-center gap-1">
                    <!-- Like -->
                    <button
                      class="flex items-center gap-1 font-mono text-xs px-2 py-1 rounded-[2px] border transition-all duration-150 disabled:opacity-40 disabled:cursor-not-allowed {myReaction ===
                      'like'
                        ? 'bg-primary text-white border-primary'
                        : 'bg-transparent text-ink-muted border-ink-faint hover:border-primary hover:text-primary'}"
                      title="Like"
                      disabled={!$isLoggedIn || isLoading}
                      onclick={() => handleReact(post.id, true)}
                    >
                      <svg
                        class="w-3.5 h-3.5"
                        viewBox="0 0 16 16"
                        fill={myReaction === "like" ? "currentColor" : "none"}
                        stroke="currentColor"
                        stroke-width="1.5"
                      >
                        <path
                          d="M2 9.5h2.5V14H2V9.5zM4.5 9.5l2-5.5a2 2 0 012 2v2h4l-1.5 6H4.5V9.5z"
                        />
                      </svg>
                      <span>{post.likes_count}</span>
                    </button>

                    <!-- Dislike -->
                    <button
                      class="flex items-center gap-1 font-mono text-xs px-2 py-1 rounded-[2px] border transition-all duration-150 disabled:opacity-40 disabled:cursor-not-allowed {myReaction ===
                      'dislike'
                        ? 'bg-accent text-white border-accent'
                        : 'bg-transparent text-ink-muted border-ink-faint hover:border-accent hover:text-accent'}"
                      title="Dislike"
                      disabled={!$isLoggedIn || isLoading}
                      onclick={() => handleReact(post.id, false)}
                    >
                      <svg
                        class="w-3.5 h-3.5"
                        viewBox="0 0 16 16"
                        fill={myReaction === "dislike"
                          ? "currentColor"
                          : "none"}
                        stroke="currentColor"
                        stroke-width="1.5"
                      >
                        <path
                          d="M14 6.5H11.5V2H14V6.5zM11.5 6.5l-2 5.5a2 2 0 01-2-2V8H3.5l1.5-6h6.5V6.5z"
                        />
                      </svg>
                      <span>{post.dislikes_count}</span>
                    </button>
                  </div>
                {/if}
              </div>

              {#if errorMap[post.id]}
                <p class="font-mono text-[10px] text-accent">
                  {errorMap[post.id]}
                </p>
              {/if}
            </div>
          {:else}
            <!-- Top mode: hover overlay -->
            <div
              class="absolute inset-0 bg-ink/70 flex flex-col items-center justify-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity duration-200"
            >
              <span
                class="font-mono text-white text-xs flex items-center gap-1"
              >
                <svg class="w-3 h-3" viewBox="0 0 14 14" fill="currentColor">
                  <path
                    d="M2 8.5h2V12H2V8.5zM4 8.5l2-5a1.8 1.8 0 011.8 1.8V7h3.2l-1.5 5H4V8.5z"
                  />
                </svg>
                {post.likes_count}
              </span>
              {#if post.title}
                <span
                  class="font-sans text-white text-[10px] text-center px-2 line-clamp-2 leading-tight"
                  >{post.title}</span
                >
              {/if}
            </div>
          {/if}
        </article>
      {/each}
    </div>
  {/if}
</div>
