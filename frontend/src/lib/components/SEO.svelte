<script>
  let {
    title = "One Photo a Day",
    description = "A minimalist photo-a-day community. One image, 16 colors, every day.",
    image = "/og-default.png",
    url = "",
    type = "website",
    noindex = false,
  } = $props();

  const SITE_NAME = "One Photo a Day";
  const fullTitle = title === SITE_NAME ? title : `${title} — ${SITE_NAME}`;
</script>

<svelte:head>
  <title>{fullTitle}</title>
  <meta name="description" content={description} />
  {#if url}
    <link rel="canonical" href={url} />
  {/if}
  {#if noindex}
    <meta name="robots" content="noindex" />
  {/if}

  <!-- Open Graph -->
  <meta property="og:site_name" content={SITE_NAME} />
  <meta property="og:title" content={fullTitle} />
  <meta property="og:description" content={description} />
  <meta property="og:image" content={image} />
  {#if url}
    <meta property="og:url" content={url} />
  {/if}
  <meta property="og:type" content={type} />

  <!-- Twitter / X -->
  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:title" content={fullTitle} />
  <meta name="twitter:description" content={description} />
  <meta name="twitter:image" content={image} />
</svelte:head>
