<script>
  import "../app.css";
  import favicon from "$lib/assets/favicon.svg";

  let { children } = $props();
</script>

<svelte:head>
  <link rel="icon" href={favicon} />
  <meta
    name="description"
    content="One Photo a Day — share a single 16-color photo every 24 hours. A minimalist, ephemeral photo community."
  />
  <meta name="robots" content="index, follow" />
  <meta property="og:type" content="website" />
  <meta property="og:title" content="One Photo a Day" />
  <meta
    property="og:description"
    content="Share one hyper-optimized 16-color photo per day. Like, follow, and browse a curated stream."
  />
  <meta name="twitter:card" content="summary" />
  <meta name="twitter:title" content="One Photo a Day" />
</svelte:head>

{@render children()}
