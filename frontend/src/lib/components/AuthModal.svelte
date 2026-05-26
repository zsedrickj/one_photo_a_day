<script>
  import { login } from "$lib/stores/auth.js";
  import { loginUser, registerUser, imageUrl } from "$lib/api/client.js";

  // ─── Props ────────────────────────────────────────────────────────────────
  const { open = false, onClose = () => {} } = $props();

  // ─── UI state ─────────────────────────────────────────────────────────────
  let tab = $state("login"); // 'login' | 'register'
  let loading = $state(false);
  let errorMsg = $state("");
  let successMsg = $state("");

  // Login fields
  let loginEmail = $state("");
  let loginPassword = $state("");

  // Register fields
  let regUsername = $state("");
  let regEmail = $state("");
  let regPassword = $state("");
  let regAvatar = $state(null); // File object
  let avatarPreview = $state("");

  function switchTab(t) {
    tab = t;
    errorMsg = "";
    successMsg = "";
  }

  function handleAvatarChange(e) {
    const file = e.target.files?.[0];
    if (!file) return;
    regAvatar = file;
    avatarPreview = URL.createObjectURL(file);
  }

  function handleBackdrop(e) {
    if (e.target === e.currentTarget) onClose();
  }

  // ─── Login submit ─────────────────────────────────────────────────────────
  async function handleLogin() {
    if (!loginEmail || !loginPassword) {
      errorMsg = "Punan ang email at password.";
      return;
    }
    loading = true;
    errorMsg = "";

    const { data, error } = await loginUser(loginEmail, loginPassword);

    if (error) {
      errorMsg =
        error === "invalid credentials" ? "Mali ang email o password." : error;
      loading = false;
      return;
    }

    login(data.token, data.user);
    loading = false;
    onClose();
  }

  // ─── Register submit ──────────────────────────────────────────────────────
  async function handleRegister() {
    if (!regUsername || !regEmail || !regPassword) {
      errorMsg = "Punan ang lahat ng required fields.";
      return;
    }

    loading = true;
    errorMsg = "";

    const form = new FormData();
    form.append("username", regUsername);
    form.append("email", regEmail);
    form.append("password", regPassword);
    if (regAvatar) form.append("avatar", regAvatar);

    const { data, error } = await registerUser(form);

    if (error) {
      errorMsg = error.includes("already taken")
        ? "Username o email ay ginagamit na."
        : error.includes("HEIC")
          ? "JPG o PNG lang ang avatar (hindi HEIC mula sa iPhone)."
          : error;
      loading = false;
      return;
    }

    // Auto-login after register
    const { data: loginData, error: loginErr } = await loginUser(
      regEmail,
      regPassword,
    );
    if (!loginErr) {
      login(loginData.token, loginData.user);
      onClose();
    } else {
      successMsg = "Account created! Mag-login ka na.";
      switchTab("login");
    }

    loading = false;
  }

  // Close on Escape key
  function handleKeydown(e) {
    if (e.key === "Escape") onClose();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
  <!-- Backdrop -->
  <!-- svelte-ignore a11y_interactive_supports_focus -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-ink/60 backdrop-blur-sm px-4"
    role="dialog"
    aria-modal="true"
    aria-label="Authentication"
    onclick={handleBackdrop}
  >
    <!-- Modal card -->
    <div
      class="w-full max-w-sm bg-surface border-2 border-ink shadow-[4px_4px_0_0_#1E293B] rounded-[2px] overflow-hidden"
    >
      <!-- Header -->
      <div class="flex border-b-2 border-ink">
        <button
          class="flex-1 py-3 font-mono text-sm font-medium transition-colors duration-150
            {tab === 'login'
            ? 'bg-ink text-white'
            : 'bg-surface text-ink-muted hover:bg-background'}"
          onclick={() => switchTab("login")}
        >
          Sign in
        </button>
        <button
          class="flex-1 py-3 font-mono text-sm font-medium transition-colors duration-150
            {tab === 'register'
            ? 'bg-ink text-white'
            : 'bg-surface text-ink-muted hover:bg-background'}"
          onclick={() => switchTab("register")}
        >
          Register
        </button>
      </div>

      <!-- Body -->
      <div class="p-6 flex flex-col gap-4">
        <!-- Wordmark -->
        <p class="font-display text-2xl text-ink text-center leading-tight">
          one photo<span class="text-primary">.</span>
        </p>

        <!-- Error / success -->
        {#if errorMsg}
          <p
            class="font-mono text-xs text-accent bg-accent/10 border border-accent/30 rounded-[2px] px-3 py-2"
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

        <!-- ── LOGIN FORM ── -->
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
                placeholder="juan@example.com"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors"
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
                placeholder="••••••••"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors"
                bind:value={loginPassword}
                onkeydown={(e) => e.key === "Enter" && handleLogin()}
              />
            </div>

            <button
              class="mt-1 w-full py-2.5 font-sans text-sm font-medium bg-primary text-white border-2 border-ink rounded-[2px] shadow-[2px_2px_0_0_#1E293B] hover:shadow-none hover:translate-x-0.5 hover:translate-y-0.5 transition-all duration-150 disabled:opacity-50 disabled:cursor-not-allowed disabled:translate-x-0 disabled:translate-y-0 disabled:shadow-[2px_2px_0_0_#1E293B] flex items-center justify-center gap-2"
              disabled={loading}
              onclick={handleLogin}
            >
              {#if loading}
                <svg
                  class="w-4 h-4 animate-spin"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path
                    d="M8 2a6 6 0 100 12A6 6 0 008 2z"
                    stroke-dasharray="20"
                    stroke-dashoffset="5"
                  />
                </svg>
              {/if}
              {loading ? "Signing in…" : "Sign in"}
            </button>
          </div>

          <!-- ── REGISTER FORM ── -->
        {:else}
          <div class="flex flex-col gap-3">
            <!-- Avatar picker -->
            <div class="flex flex-col gap-1">
              <!-- svelte-ignore a11y_label_has_associated_control -->
              <label
                class="font-mono text-[10px] uppercase tracking-widest text-ink-muted"
              >
                Avatar <span class="normal-case">(optional)</span>
              </label>
              <label class="flex items-center gap-3 cursor-pointer group">
                <!-- Preview -->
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
                placeholder="juandelacruz"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors"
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
                placeholder="juan@example.com"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors"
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
                placeholder="••••••••"
                class="w-full font-mono text-sm text-ink bg-background border-2 border-ink-faint focus:border-primary rounded-[2px] px-3 py-2 outline-none transition-colors"
                bind:value={regPassword}
              />
            </div>

            <button
              class="mt-1 w-full py-2.5 font-sans text-sm font-medium bg-primary text-white border-2 border-ink rounded-[2px] shadow-[2px_2px_0_0_#1E293B] hover:shadow-none hover:translate-x-[2px] hover:translate-y-[2px] transition-all duration-150 disabled:opacity-50 disabled:cursor-not-allowed disabled:translate-x-0 disabled:translate-y-0 disabled:shadow-[2px_2px_0_0_#1E293B] flex items-center justify-center gap-2"
              disabled={loading}
              onclick={handleRegister}
            >
              {#if loading}
                <svg
                  class="w-4 h-4 animate-spin"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path
                    d="M8 2a6 6 0 100 12A6 6 0 008 2z"
                    stroke-dasharray="20"
                    stroke-dashoffset="5"
                  />
                </svg>
              {/if}
              {loading ? "Creating account…" : "Create account"}
            </button>

            <p class="font-mono text-[10px] text-ink-muted text-center">
              Ang avatar mo ay ia-auto-process sa 16 colors.
            </p>
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}
