<script>
  import { goto } from "$app/navigation";
  import { page } from "$app/stores";
  import { isLoggedIn, currentUser, logout } from "$lib/stores/auth.js";
  import { imageUrl } from "$lib/api/client.js";
  import ThemeToggle from "$lib/components/ThemeToggle.svelte";

  const { onLoginClick = () => {} } = $props();

  let menuOpen = $state(false);

  function handleLogout() {
    logout();
    menuOpen = false;
    if ($page.url.pathname.startsWith("/profile")) {
      goto("/");
    }
  }
</script>

<header
  class="sticky top-0 z-50 bg-background/95 backdrop-blur-sm border-b border-ink-faint"
>
  <nav
    class="max-w-5xl mx-auto px-4 h-14 flex items-center justify-between gap-4"
  >
    <a
      href="/"
      class="font-display text-xl text-ink leading-none tracking-tight hover:text-primary transition-colors duration-200"
    >
      one photo<span class="text-primary">.</span>
    </a>

    <div class="flex items-center gap-3">
      <ThemeToggle />

      {#if $isLoggedIn}
        <div class="relative">
          <button
            class="flex items-center gap-2"
            onclick={() => (menuOpen = !menuOpen)}
            aria-expanded={menuOpen}
            aria-haspopup="true"
          >
            {#if $currentUser?.avatar_url}
              <img
                src={imageUrl($currentUser.avatar_url)}
                alt="{$currentUser.username} avatar"
                class="w-8 h-8 rounded-[2px] pixel-frame object-cover pixelated"
              />
            {:else}
              <span
                class="w-8 h-8 rounded-[2px] bg-primary-100 border-2 border-ink flex items-center justify-center font-mono text-xs font-medium text-primary-700"
              >
                {($currentUser?.username ?? "?")[0].toUpperCase()}
              </span>
            {/if}

            <span class="hidden sm:block font-mono text-sm text-ink">
              {$currentUser?.username}
            </span>

            <svg
              class="w-3.5 h-3.5 text-ink-muted transition-transform duration-200 {menuOpen
                ? 'rotate-180'
                : ''}"
              viewBox="0 0 12 12"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <path d="M2 4l4 4 4-4" />
            </svg>
          </button>

          {#if menuOpen}
            <div
              class="absolute right-0 top-full mt-2 w-44 bg-surface border border-ink-faint shadow-card rounded-[6px] py-1 z-50"
            >
              <a
                href="/profile/{$currentUser?.username}"
                class="flex items-center gap-2 px-4 py-2.5 font-sans text-sm text-ink hover:bg-background transition-colors"
                onclick={() => (menuOpen = false)}
              >
                <svg
                  class="w-4 h-4 text-ink-muted"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.5"
                >
                  <circle cx="8" cy="5" r="3" />
                  <path d="M2 14c0-3.314 2.686-6 6-6s6 2.686 6 6" />
                </svg>
                My Profile
              </a>

              <div class="my-1 border-t border-ink-faint"></div>

              <button
                class="w-full flex items-center gap-2 px-4 py-2.5 font-sans text-sm text-accent hover:bg-background transition-colors"
                onclick={handleLogout}
              >
                <svg
                  class="w-4 h-4"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.5"
                >
                  <path
                    d="M6 2H3a1 1 0 00-1 1v10a1 1 0 001 1h3M10 11l3-3-3-3M13 8H6"
                  />
                </svg>
                Sign out
              </button>
            </div>
          {/if}
        </div>
      {:else}
        <button
          class="font-sans text-sm font-medium px-4 py-1.5 rounded-[2px] bg-primary text-white border-2 border-ink shadow-[2px_2px_0_0_#1E293B] hover:shadow-none hover:translate-x-[2px] hover:translate-y-[2px] transition-all duration-150 ease-out active:scale-95"
          onclick={onLoginClick}
        >
          Sign in
        </button>
      {/if}
    </div>
  </nav>
</header>

{#if menuOpen}
  <button
    class="fixed inset-0 z-40 w-full h-full cursor-default bg-transparent"
    aria-label="Close menu"
    onclick={() => (menuOpen = false)}
    onkeydown={(e) => e.key === "Escape" && (menuOpen = false)}
  ></button>
{/if}
