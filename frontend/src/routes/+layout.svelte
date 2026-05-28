<script>
  import "../app.css";
  import { onMount } from "svelte";
  import { theme } from "$lib/stores/theme.js";

  let { children } = $props();

  onMount(() => {
    const stored = localStorage.getItem("theme");
    const prefersDark = window.matchMedia(
      "(prefers-color-scheme: dark)",
    ).matches;
    const initial = stored ?? (prefersDark ? "dark" : "light");
    theme.set(initial);
  });
</script>

<svelte:head>
  <script>
    (function () {
      const t = localStorage.getItem("theme");
      const d =
        t ??
        (window.matchMedia("(prefers-color-scheme: dark)").matches
          ? "dark"
          : "light");
      document.documentElement.setAttribute("data-theme", d);
    })();
  </script>
</svelte:head>

{@render children()}
