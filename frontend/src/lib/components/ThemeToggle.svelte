<script>
  import { theme } from "$lib/stores/theme.js";
</script>

<button
  onclick={() => theme.toggle()}
  aria-label="Toggle theme"
  class="w-8 h-8 flex items-center justify-center rounded-[2px] border border-ink-faint text-ink-muted hover:text-ink hover:border-ink-muted transition-all duration-150"
  title={$theme === "dark" ? "Switch to light mode" : "Switch to dark mode"}
>
  {#if $theme === "dark"}
    <svg width="15" height="15" viewBox="0 0 15 15" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
      <circle cx="7.5" cy="7.5" r="2.5" />
      <path d="M7.5 1v1M7.5 13v1M1 7.5h1M13 7.5h1M3.05 3.05l.7.7M11.25 11.25l.7.7M11.25 3.75l-.7.7M3.75 11.25l-.7.7" />
    </svg>
  {:else}
    <svg width="15" height="15" viewBox="0 0 15 15" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
      <path d="M12.5 9A5.5 5.5 0 016 2.5a5.5 5.5 0 100 10 5.5 5.5 0 006.5-3.5z" />
    </svg>
  {/if}
</button>