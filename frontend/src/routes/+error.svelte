<script>
  import NotFoundPage from "$lib/components/NotFoundPage.svelte";

  const { error, status } = $props();

  const message =
    status === 404
      ? "We couldn't find the page you're looking for."
      : (error?.message ?? "Something went wrong.");
</script>

{#if status === 404}
  <NotFoundPage {status} {message} />
{:else}
  <NotFoundPage {status} {message} />
{/if}
