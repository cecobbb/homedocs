<script lang="ts">
  import { Eye, EyeOff, Lock, Moon, Sun } from '@lucide/svelte';
  import { api, ApiError } from '../lib/api';
  import BrandLogo from '../lib/components/BrandLogo.svelte';
  import { app } from '../lib/stores.svelte';

  let username = $state('');
  let password = $state('');
  let confirmPassword = $state('');
  let showPassword = $state(false);
  let submitting = $state(false);
  let errorMsg = $state('');
  let confirmInputEl: HTMLInputElement | undefined = $state();

  const isSetup = $derived(!app.auth.setupComplete);

  $effect(() => {
    const el = confirmInputEl;
    if (!el || !isSetup) return;
    if (confirmPassword && password !== confirmPassword) {
      el.setCustomValidity('Passwords do not match.');
    } else {
      el.setCustomValidity('');
    }
  });

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (submitting) return;
    errorMsg = '';

    if (isSetup) {
      if (username.trim().length < 2) {
        errorMsg = 'Username must be at least 2 characters.';
        return;
      }
      if (password.length < 8) {
        errorMsg = 'Password must be at least 8 characters.';
        return;
      }
      if (password !== confirmPassword) {
        errorMsg = 'Passwords do not match.';
        return;
      }
    }

    submitting = true;
    try {
      const res = isSetup
        ? await api.setup(username.trim(), password)
        : await api.login(username.trim(), password);
      app.auth = { ...res, setupComplete: true };
      await app.loadReferenceData();
      app.bumpRevision();
      app.notify(isSetup ? 'Household vault initialized' : 'Signed in', 'success');
    } catch (err) {
      errorMsg = err instanceof ApiError ? err.message : 'Authentication failed';
    } finally {
      submitting = false;
    }
  }
</script>

<main class="flex min-h-dvh flex-col items-center justify-center bg-slate-50 px-4 py-12 dark:bg-[#0B1120]">
  <div class="absolute top-4 right-4">
    <button
      type="button"
      onclick={() => app.toggleThemeQuick()}
      aria-label={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      class="rounded-lg border border-slate-200 bg-white p-2 text-slate-600 shadow-xs hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-300 dark:hover:bg-slate-800"
    >
      {#if app.isDark}
        <Sun class="h-4 w-4" />
      {:else}
        <Moon class="h-4 w-4" />
      {/if}
    </button>
  </div>

  <div class="w-full max-w-sm overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-md shadow-slate-900/5 dark:border-slate-800 dark:bg-slate-900 dark:shadow-none">
    <div
      class="h-1 w-full bg-gradient-to-r from-slate-900 via-blue-600 to-emerald-500 dark:from-blue-500 dark:via-blue-400 dark:to-emerald-400"
      aria-hidden="true"
    ></div>

    <div class="p-6">
      <div class="flex flex-col items-center text-center">
        <BrandLogo variant="vertical" size="lg" showSubtitle />
        <h1 class="mt-4 text-base font-semibold tracking-tight text-slate-900 dark:text-white">
          {isSetup ? 'Create your household vault' : 'Sign in to your vault'}
        </h1>
      </div>

      <form method="POST" onsubmit={handleSubmit} class="mt-6 space-y-4">
        {#if errorMsg}
          <div
            role="alert"
            class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
          >
            {errorMsg}
          </div>
        {/if}

        <div>
          <label for="auth-username" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
            Username
          </label>
          <input
            id="auth-username"
            name="username"
            type="text"
            required
            minlength={isSetup ? 2 : undefined}
            autocomplete="username"
            autocorrect="off"
            autocapitalize="none"
            spellcheck="false"
            enterkeyhint="next"
            bind:value={username}
            placeholder="household"
            class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
          />
        </div>

        <div>
          <label for="auth-password" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
            Password
          </label>
          {#if isSetup}
            <p id="password-hint" class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
              At least 8 characters.
            </p>
          {/if}
          <div class="relative mt-1.5">
            <input
              id="auth-password"
              name="password"
              type={showPassword ? 'text' : 'password'}
              required
              minlength={isSetup ? 8 : undefined}
              autocomplete={isSetup ? 'new-password' : 'current-password'}
              enterkeyhint={isSetup ? 'next' : 'done'}
              bind:value={password}
              aria-describedby={isSetup ? 'password-hint' : undefined}
              class="block w-full rounded-lg border border-slate-200 bg-white py-2 pr-10 pl-3 text-sm text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
            />
            <button
              type="button"
              aria-pressed={showPassword}
              aria-label={showPassword ? 'Hide password' : 'Show password'}
              aria-describedby="toggle-pw-warning"
              onclick={() => (showPassword = !showPassword)}
              class="absolute inset-y-0 right-0 flex items-center px-3 text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200"
            >
              {#if showPassword}
                <EyeOff class="h-4 w-4" />
              {:else}
                <Eye class="h-4 w-4" />
              {/if}
            </button>
            <span id="toggle-pw-warning" class="sr-only">
              Warning: this will display your password on the screen.
            </span>
          </div>
        </div>

        {#if isSetup}
          <div>
            <label for="auth-confirm" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
              Confirm Password
            </label>
            <input
              bind:this={confirmInputEl}
              id="auth-confirm"
              name="confirmPassword"
              type={showPassword ? 'text' : 'password'}
              required
              minlength={8}
              autocomplete="new-password"
              enterkeyhint="done"
              bind:value={confirmPassword}
              class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
            />
          </div>
        {/if}

        <button
          type="submit"
          disabled={submitting}
          class="flex w-full items-center justify-center gap-2 rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-medium text-white shadow-xs shadow-blue-600/20 transition-colors hover:bg-blue-700 disabled:opacity-50 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
        >
          <Lock class="h-4 w-4" />
          <span>{submitting ? 'Please wait...' : isSetup ? 'Create Household Vault' : 'Sign In'}</span>
        </button>
      </form>
    </div>
  </div>
</main>
