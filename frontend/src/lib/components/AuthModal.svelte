<script>
  import { onMount } from "svelte";
  import { login } from "$lib/stores/auth.js";
  import { loginUser, registerUser } from "$lib/api/client.js";
  import {
    validateLogin,
    validateRegister,
    LIMITS,
  } from "$lib/utils/validation.js";
  import SEO from "$lib/components/SEO.svelte";

  const { open = false, onClose = () => {} } = $props();

  const TIMEZONE_OPTIONS = [
    { value: "Asia/Manila", label: "Philippines (PHT, UTC+8)" },
    { value: "Asia/Tokyo", label: "Japan (JST, UTC+9)" },
    { value: "Asia/Singapore", label: "Singapore (UTC+8)" },
    { value: "Asia/Hong_Kong", label: "Hong Kong (UTC+8)" },
    { value: "Asia/Seoul", label: "South Korea (KST, UTC+9)" },
    { value: "Asia/Jakarta", label: "Indonesia, Jakarta (WIB, UTC+7)" },
    { value: "Asia/Bangkok", label: "Thailand (ICT, UTC+7)" },
    { value: "Asia/Dubai", label: "Dubai (GST, UTC+4)" },
    { value: "Europe/London", label: "United Kingdom (London)" },
    { value: "Europe/Paris", label: "Central Europe (Paris)" },
    { value: "America/New_York", label: "US Eastern (New York)" },
    { value: "America/Chicago", label: "US Central (Chicago)" },
    { value: "America/Denver", label: "US Mountain (Denver)" },
    { value: "America/Los_Angeles", label: "US Pacific (Los Angeles)" },
    { value: "Pacific/Honolulu", label: "Hawaii (Honolulu)" },
    { value: "Australia/Sydney", label: "Australia Eastern (Sydney)" },
  ];

  let tab = $state("login");
  let loading = $state(false);
  let errorMsg = $state("");
  let successMsg = $state("");

  let loginEmail = $state("");
  let loginPassword = $state("");

  let regUsername = $state("");
  let regEmail = $state("");
  let regPassword = $state("");
  let regAvatar = $state(null);
  let avatarPreview = $state("");
  let regTimezone = $state("Asia/Manila");

  onMount(() => {
    const detected =
      Intl.DateTimeFormat().resolvedOptions().timeZone || "Asia/Manila";
    if (TIMEZONE_OPTIONS.some((tz) => tz.value === detected)) {
      regTimezone = detected;
    }
  });

  function resetRegisterForm() {
    regUsername = "";
    regEmail = "";
    regPassword = "";
    regAvatar = null;
    if (avatarPreview) URL.revokeObjectURL(avatarPreview);
    avatarPreview = "";
  }

  function switchTab(t) {
    tab = t;
    errorMsg = "";
    successMsg = "";
  }

  function handleAvatarChange(e) {
    const file = e.target.files?.[0];
    if (!file) return;

    const check = validateRegister({
      username: regUsername || "abc",
      email: regEmail || "a@b.co",
      password: regPassword || "password1",
      avatarFile: file,
    });
    if (!check.ok && check.error.includes("Avatar")) {
      errorMsg = check.error;
      return;
    }

    regAvatar = file;
    avatarPreview = URL.createObjectURL(file);
    errorMsg = "";
  }

  function handleBackdrop(e) {
    if (e.target === e.currentTarget) onClose();
  }

  async function handleLogin() {
    const check = validateLogin(loginEmail, loginPassword);
    if (!check.ok) {
      errorMsg = check.error;
      return;
    }

    loading = true;
    errorMsg = "";

    const { data, error } = await loginUser(check.email, check.password);

    if (error) {
      errorMsg =
        error === "invalid credentials" ? "Invalid email or password." : error;
      loading = false;
      return;
    }

    login(data.token, data.user);
    loading = false;
    onClose();
  }

  async function handleRegister() {
    const check = validateRegister({
      username: regUsername,
      email: regEmail,
      password: regPassword,
      avatarFile: regAvatar,
    });
    if (!check.ok) {
      errorMsg = check.error;
      return;
    }

    loading = true;
    errorMsg = "";

    const form = new FormData();
    form.append("username", check.username);
    form.append("email", check.email);
    form.append("password", check.password);
    form.append("timezone", regTimezone);
    if (regAvatar) form.append("avatar", regAvatar);

    const { error } = await registerUser(form);

    if (error) {
      errorMsg = error.includes("already taken")
        ? "Username or email is already taken."
        : error.includes("HEIC") || error.includes("avatar must")
          ? error
          : error;
      loading = false;
      return;
    }

    const { data: loginData, error: loginErr } = await loginUser(
      check.email,
      check.password,
    );
    if (!loginErr) {
      resetRegisterForm();
      login(loginData.token, loginData.user);
      onClose();
    } else {
      successMsg = "Account created! Please sign in.";
      switchTab("login");
      loginEmail = check.email;
      resetRegisterForm();
    }

    loading = false;
  }

  function handleKeydown(e) {
    if (e.key === "Escape") onClose();
  }
</script>

<!-- Prevent search engines from indexing the page while modal is open -->
{#if open}
  <SEO noindex={true} />
{/if}

<svelte:window onkeydown={handleKeydown} />

{#if open}
  <!-- svelte-ignore a11y_interactive_supports_focus -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm px-4"
    role="dialog"
    aria-modal="true"
    aria-label="Authentication"
    onclick={handleBackdrop}
  >
    <div
      class="w-full max-w-sm bg-surface border-2 border-ink rounded-[2px] overflow-hidden"
      style="box-shadow: 4px 4px 0 0 var(--color-ink)"
    >
      <!-- ── Tab switcher ── -->
      <div class="flex border-b-2 border-ink">
        <button
          type="button"
          class="flex-1 py-3 font-mono text-sm font-medium transition-colors duration-150
            {tab === 'login'
            ? 'bg-ink text-background'
            : 'bg-surface text-ink-muted hover:bg-background'}"
          onclick={() => switchTab("login")}
        >
          Sign in
        </button>
        <button
          type="button"
          class="flex-1 py-3 font-mono text-sm font-medium transition-colors duration-150
            {tab === 'register'
            ? 'bg-ink text-background'
            : 'bg-surface text-ink-muted hover:bg-background'}"
          onclick={() => switchTab("register")}
        >
          Register
        </button>
      </div>

      <div class="p-6 flex flex-col gap-4">
        <p class="font-display text-2xl text-ink text-center leading-tight">
          one photo<span class="text-primary">.</span>
        </p>

        {#if errorMsg}
          <p
            class="font-mono text-xs text-accent bg-accent/10 border border-accent/30 rounded-[2px] px-3 py-2"
            role="alert"
          >
            {errorMsg}
          </p>
        {/if}
        {#if successMsg}
          <p
            class="font-mono text-xs text-success bg-success/10 border border-success/30 rounded-[2px] px-3 py-2"
          >
            {successMsg}
          </p>
        {/if}

        {#if tab === "login"}
          <div class="flex flex-col gap-3">
            <div class="flex flex-col gap-1">
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
                for="login-email"
              >
                Email
              </label>
              <input
                id="login-email"
                type="email"
                autocomplete="email"
                required
                placeholder="juan@example.com"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors placeholder:text-ink-muted/50"
                bind:value={loginEmail}
                onkeydown={(e) => e.key === "Enter" && handleLogin()}
              />
            </div>

            <div class="flex flex-col gap-1">
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
                for="login-password"
              >
                Password
              </label>
              <input
                id="login-password"
                type="password"
                autocomplete="current-password"
                required
                minlength={LIMITS.passwordMin}
                placeholder="••••••••"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors placeholder:text-ink-muted/50"
                bind:value={loginPassword}
                onkeydown={(e) => e.key === "Enter" && handleLogin()}
              />
            </div>

            <button
              type="button"
              class="mt-1 w-full py-2.5 font-sans text-sm font-medium bg-primary text-white border-2 border-ink rounded-[2px] hover:opacity-90 hover:translate-x-0.5 hover:translate-y-0.5 transition-all duration-150 disabled:opacity-50"
              style="box-shadow: 2px 2px 0 0 var(--color-ink)"
              disabled={loading}
              onclick={handleLogin}
            >
              {loading ? "Signing in…" : "Sign in"}
            </button>
          </div>
        {:else}
          <div class="flex flex-col gap-3">
            <div class="flex flex-col gap-1">
              <span
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
              >
                Avatar <span class="normal-case">(optional)</span>
              </span>
              <label class="flex items-center gap-3 cursor-pointer group">
                <div
                  class="w-14 h-14 rounded-[2px] border-2 border-ink-faint group-hover:border-primary transition-colors overflow-hidden flex items-center justify-center bg-background shrink-0"
                >
                  {#if avatarPreview}
                    <img
                      src={avatarPreview}
                      alt="Avatar preview"
                      class="w-full h-full object-cover pixelated"
                    />
                  {:else}
                    <svg
                      class="w-6 h-6 text-ink-faint"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.5"
                      aria-hidden="true"
                    >
                      <circle cx="12" cy="8" r="4" />
                      <path d="M4 20c0-4 3.582-7 8-7s8 3 8 7" />
                    </svg>
                  {/if}
                </div>
                <span
                  class="font-mono text-xs text-ink-muted group-hover:text-primary transition-colors"
                >
                  {avatarPreview ? "Change photo" : "Choose photo"}
                </span>
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/gif,image/webp"
                  class="hidden"
                  onchange={handleAvatarChange}
                />
              </label>
            </div>

            <div class="flex flex-col gap-1">
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
                for="reg-username"
              >
                Username <span class="text-accent">*</span>
              </label>
              <input
                id="reg-username"
                type="text"
                autocomplete="username"
                required
                minlength={LIMITS.usernameMin}
                maxlength={LIMITS.usernameMax}
                pattern="[a-zA-Z0-9_]{(3, 30)}"
                title="3–30 characters: letters, numbers, underscore"
                placeholder="juandelacruz"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors placeholder:text-ink-muted/50"
                bind:value={regUsername}
              />
            </div>

            <div class="flex flex-col gap-1">
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
                for="reg-email"
              >
                Email <span class="text-accent">*</span>
              </label>
              <input
                id="reg-email"
                type="email"
                autocomplete="email"
                required
                placeholder="juan@example.com"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors placeholder:text-ink-muted/50"
                bind:value={regEmail}
              />
            </div>

            <div class="flex flex-col gap-1">
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
                for="reg-password"
              >
                Password <span class="text-accent">*</span>
              </label>
              <input
                id="reg-password"
                type="password"
                autocomplete="new-password"
                required
                minlength={LIMITS.passwordMin}
                maxlength={LIMITS.passwordMax}
                placeholder="••••••••"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors placeholder:text-ink-muted/50"
                bind:value={regPassword}
              />
              <p class="font-mono text-[10px] text-ink-muted">
                At least {LIMITS.passwordMin} characters.
              </p>
            </div>

            <div class="flex flex-col gap-1">
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
                for="reg-timezone"
              >
                Daily reset timezone <span class="text-accent">*</span>
              </label>
              <select
                id="reg-timezone"
                required
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors"
                bind:value={regTimezone}
              >
                {#each TIMEZONE_OPTIONS as timezone (timezone.value)}
                  <option value={timezone.value}>{timezone.label}</option>
                {/each}
              </select>
              <p class="font-mono text-[10px] text-ink-muted">
                This controls when your one-photo-a-day limit resets.
              </p>
            </div>

            <button
              type="button"
              class="mt-1 w-full py-2.5 font-sans text-sm font-medium bg-primary text-white border-2 border-ink rounded-[2px] hover:opacity-90 hover:translate-x-[2px] hover:translate-y-[2px] transition-all duration-150 disabled:opacity-50"
              style="box-shadow: 2px 2px 0 0 var(--color-ink)"
              disabled={loading}
              onclick={handleRegister}
            >
              {loading ? "Creating account…" : "Create account"}
            </button>

            <p class="font-mono text-[10px] text-ink-muted text-center">
              Avatars are processed to 16 colors (PNG).
            </p>
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}
