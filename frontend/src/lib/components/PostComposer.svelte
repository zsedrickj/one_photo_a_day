<script>
  import { get } from "svelte/store";
  import { token, currentUser, isLoggedIn } from "$lib/stores/auth.js";
  import { createPost, imageUrl } from "$lib/api/client.js";
  import { validatePost, wordCount, LIMITS } from "$lib/utils/validation.js";

  const {
    placeholder = "What's on your mind?",
    postedToday = false,
    onPosted = () => {},
    onLoginRequired = () => {},
  } = $props();

  let text = $state("");
  let imageFile = $state(null);
  let imagePreview = $state("");
  let isPublic = $state(true);
  let submitting = $state(false);
  let errorMsg = $state("");
  let postedTodayLocked = $state(false);

  let fileInput;

  const cannotPost = $derived(postedToday || postedTodayLocked);
  const titleWords = $derived(wordCount(text));

  const avatarSrc = $derived(
    $currentUser?.avatar_url ? imageUrl($currentUser.avatar_url) : "",
  );
  const username = $derived($currentUser?.username ?? "User");

  function handleFileChange(e) {
    const file = e.target.files?.[0];
    if (!file) return;

    const check = validatePost({ title: text, imageFile: file });
    if (!check.ok && check.error.includes("Photo")) {
      errorMsg = check.error;
      if (fileInput) fileInput.value = "";
      return;
    }

    if (imagePreview) URL.revokeObjectURL(imagePreview);
    imageFile = file;
    imagePreview = URL.createObjectURL(file);
    errorMsg = "";
  }

  function triggerFile() {
    if (!$isLoggedIn) {
      onLoginRequired();
      return;
    }
    fileInput?.click();
  }

  function clearImage({ revoke = true } = {}) {
    if (revoke && imagePreview) URL.revokeObjectURL(imagePreview);
    imageFile = null;
    imagePreview = "";
    if (fileInput) fileInput.value = "";
  }

  async function submit() {
    if (!$isLoggedIn) {
      onLoginRequired();
      return;
    }

    if (cannotPost) return;

    const check = validatePost({ title: text, imageFile });
    if (!check.ok) {
      errorMsg = check.error;
      return;
    }

    submitting = true;
    errorMsg = "";

    const form = new FormData();
    form.append("title", check.title);
    form.append("image", imageFile);
    form.append("is_public", isPublic ? "true" : "false");

    const { data, error } = await createPost(form, get(token));
    submitting = false;

    if (error) {
      errorMsg = error;
      if (error === "you can only post once per day") {
        postedTodayLocked = true;
      }
      return;
    }

    postedTodayLocked = true;
    const savedTitle = check.title;
    const savedPublic = isPublic;
    const savedPreview = imagePreview;
    text = "";
    clearImage({ revoke: false });
    isPublic = true;

    await Swal.fire({
      icon: "success",
      title: "Posted!",
      text: "Your photo has been shared successfully.",
      confirmButtonText: "Nice!",
      timer: 3000,
      timerProgressBar: true,
    });

    onPosted({
      ...data,
      title: savedTitle,
      is_public: savedPublic,
      image_url: savedPreview,
    });
  }

  function handleKeydown(e) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      submit();
    }
  }
</script>

<svelte:head>
  <script src="https://cdn.jsdelivr.net/npm/sweetalert2@11"></script>
</svelte:head>

<div
  class="w-full bg-surface border-2 border-ink rounded-[2px] p-3 shadow-[4px_4px_0_0_#1E293B]"
>
  <div class="flex gap-3 items-start">
    {#if avatarSrc}
      <img
        src={avatarSrc}
        alt="avatar"
        class="w-9 h-9 rounded-[2px] border-2 border-ink-faint object-cover shrink-0 pixelated"
      />
    {:else}
      <span
        class="w-9 h-9 rounded-[2px] bg-primary-100 border-2 border-ink flex items-center justify-center font-mono text-xs font-medium text-primary-700 shrink-0"
      >
        {username[0]?.toUpperCase() ?? "?"}
      </span>
    {/if}

    <div class="flex-1 flex flex-col gap-2">
      <textarea
        bind:value={text}
        onkeydown={handleKeydown}
        rows="2"
        maxlength="2000"
        placeholder={`${placeholder}, ${username}?`}
        disabled={submitting || cannotPost}
        aria-describedby="title-word-count"
        class="w-full resize-none bg-transparent text-ink font-mono text-sm outline-none placeholder:text-ink-muted disabled:opacity-50"
      ></textarea>
      <p
        id="title-word-count"
        class="font-mono text-[10px] {titleWords > LIMITS.titleMaxWords
          ? 'text-accent'
          : 'text-ink-muted'}"
      >
        {titleWords} / {LIMITS.titleMaxWords} words
      </p>

      {#if imagePreview}
        <div class="relative w-fit">
          <img
            src={imagePreview}
            alt="Preview"
            class="max-h-32 rounded-[2px] border-2 border-ink-faint object-cover pixelated"
          />
          <button
            type="button"
            class="absolute -top-2 -right-2 w-5 h-5 bg-accent text-white text-xs border border-ink rounded-full"
            onclick={clearImage}
            disabled={submitting}
            aria-label="Remove image"
          >
            ×
          </button>
        </div>
      {/if}

      <label
        class="flex items-center gap-2 w-fit cursor-pointer {cannotPost
          ? 'opacity-50 pointer-events-none'
          : ''}"
      >
        <input
          type="checkbox"
          bind:checked={isPublic}
          disabled={submitting || cannotPost}
          class="rounded-[2px] border-2 border-ink-faint"
        />
        <span class="font-mono text-[11px] text-ink-muted">
          Public post (visible on feed)
        </span>
      </label>

      {#if cannotPost}
        <p class="font-mono text-[11px] text-ink-muted">
          You have already posted today. Come back tomorrow for another photo!
        </p>
      {:else if errorMsg}
        <p class="font-mono text-[11px] text-accent" role="alert">{errorMsg}</p>
      {/if}
    </div>
  </div>

  <div class="flex items-center justify-between mt-3">
    <div class="flex items-center gap-2">
      <button
        type="button"
        class="p-1.5 border-2 border-ink-faint rounded-[2px] hover:border-primary transition"
        title="Attach image (required)"
        onclick={triggerFile}
        disabled={submitting || cannotPost}
      >
        📷
      </button>

      <input
        bind:this={fileInput}
        type="file"
        accept="image/jpeg,image/png,image/gif,image/webp"
        class="hidden"
        onchange={handleFileChange}
      />
    </div>

    <button
      type="button"
      class="px-3 py-1.5 bg-primary text-white font-mono text-xs border-2 border-ink rounded-[2px] shadow-[2px_2px_0_0_#1E293B] hover:translate-x-[2px] hover:translate-y-[2px] transition disabled:opacity-40"
      disabled={cannotPost ||
        !imageFile ||
        submitting ||
        titleWords > LIMITS.titleMaxWords}
      title={cannotPost ? "One post per day" : undefined}
      onclick={submit}
    >
      {submitting ? "Posting…" : cannotPost ? "Posted today" : "Post"}
    </button>
  </div>
</div>
