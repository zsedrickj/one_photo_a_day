<script>
  import { goto } from "$app/navigation";
  import Navbar from "$lib/components/Navbar.svelte";
  import SEO from "$lib/components/SEO.svelte";

  const {
    status = 404,
    message = "We couldn't find the page you're looking for.",
  } = $props();
</script>

<SEO
  title="404 — One Photo a Day"
  description="Page not found on One Photo a Day."
  url="https://yoursite.com/404"
  type="website"
  noindex={true}
/>

<Navbar />

<main
  class="min-h-screen bg-background flex items-center justify-center px-4 py-16"
>
  <div class="w-full max-w-3xl">
    <div
      class="bg-surface border-2 border-ink-faint shadow-[2px_2px_0_0_#1E293B] rounded-[2px] p-10"
    >
      <div class="flex flex-col gap-8">
        <div
          class="inline-flex items-center gap-2 rounded-full bg-ink-faint px-3 py-1.5 text-xs font-mono uppercase tracking-[0.18em] text-ink"
        >
          {status}
        </div>

        <div class="space-y-4">
          <h1 class="text-5xl font-display text-ink">Page not found.</h1>
          <p class="max-w-2xl font-mono text-sm text-ink-muted">
            {message} Try going back home or checking the URL for typos.
          </p>
        </div>

        <div class="flex justify-start">
          <!-- svelte-ignore event_directive_deprecated -->
          <button
            class="rounded-[2px] bg-primary px-5 py-3 text-sm font-mono text-white border-2 border-ink shadow-[2px_2px_0_0_#1E293B] hover:shadow-none transition cursor-pointer"
            on:click={() => goto("/")}
          >
            Back home
          </button>
        </div>
      </div>
    </div>
  </div>
</main>
