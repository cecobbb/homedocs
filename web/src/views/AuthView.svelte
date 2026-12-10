<script lang="ts">
  import { Eye, EyeOff, Lock, Moon, Sun } from '@lucide/svelte';
  import { api, ApiError } from '../lib/api';
  import { app } from '../lib/stores.svelte';

  let username = $state('');
  let password = $state('');
  let confirmPassword = $state('');
  let showPassword = $state(false);
  let submitting = $state(false);
  let errorMsg = $state('');

  const isSetup = $derived(!app.auth.setupComplete);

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

<main class="flex min-h-dvh flex-col items-center justify-center bg-zinc-50 px-4 py-12 dark:bg-zinc-950">
  <div class="absolute top-4 right-4">
    <button
      type="button"
      onclick={() => app.toggleThemeQuick()}
      aria-label={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      class="rounded-lg border border-zinc-200 bg-white p-2 text-zinc-600 hover:bg-zinc-100 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800"
    >
      {#if app.isDark}
        <Sun class="h-4 w-4" />
      {:else}
        <Moon class="h-4 w-4" />
      {/if}
    </button>
  </div>

  <div class="w-full max-w-sm rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm dark:border-zinc-800 dark:bg-zinc-900">
    <div class="flex items-center gap-2.5">
      <span class="flex h-8 w-8 items-center justify-center rounded-lg bg-zinc-900 text-sm font-bold text-white dark:bg-zinc-100 dark:text-zinc-900">
        H
      </span>
      <div>
        <h1 class="text-base font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
          {isSetup ? 'Set up HomeDocs' : 'Sign in to HomeDocs'}
        </h1>
        <p class="text-xs text-zinc-500 dark:text-zinc-400">
          {isSetup ? 'Create your household vault account' : 'Documents & warranty expiration vault'}
        </p>
      </div>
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
        <label for="auth-username" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
          Username
        </label>
        <input
          id="auth-username"
          name="username"
          type="text"
          required
          autocomplete="username"
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
          bind:value={username}
          placeholder="household"
          class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400 dark:border-zinc-700 dark:bg-zinc-950 dark:text-zinc-100"
        />
      </div>

      <div>
        <label for="auth-password" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
          Password
        </label>
        <div class="relative mt-1.5">
          <input
            id="auth-password"
            name="password"
            type={showPassword ? 'text' : 'password'}
            required
            minlength={isSetup ? 8 : undefined}
            autocomplete={isSetup ? 'new-password' : 'current-password'}
            bind:value={password}
            aria-describedby={isSetup ? 'password-hint' : undefined}
            class="block w-full rounded-lg border border-zinc-200 bg-white py-2 pr-10 pl-3 text-sm text-zinc-900 dark:border-zinc-700 dark:bg-zinc-950 dark:text-zinc-100"
          />
          <button
            type="button"
            aria-pressed={showPassword}
            aria-label={showPassword ? 'Hide password' : 'Show password'}
            onclick={() => (showPassword = !showPassword)}
            class="absolute inset-y-0 right-0 flex items-center px-3 text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-200"
          >
            {#if showPassword}
              <EyeOff class="h-4 w-4" />
            {:else}
              <Eye class="h-4 w-4" />
            {/if}
          </button>
        </div>
        {#if isSetup}
          <p id="password-hint" class="mt-1 text-[11px] text-zinc-500 dark:text-zinc-400">
            At least 8 characters.
          </p>
        {/if}
      </div>

      {#if isSetup}
        <div>
          <label for="auth-confirm" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
            Confirm Password
          </label>
          <input
            id="auth-confirm"
            name="confirmPassword"
            type={showPassword ? 'text' : 'password'}
            required
            minlength="8"
            autocomplete="new-password"
            bind:value={confirmPassword}
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 dark:border-zinc-700 dark:bg-zinc-950 dark:text-zinc-100"
          />
        </div>
      {/if}

      <button
        type="submit"
        disabled={submitting}
        class="flex w-full items-center justify-center gap-2 rounded-lg bg-zinc-900 px-4 py-2.5 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-200"
      >
        <Lock class="h-4 w-4" />
        <span>{submitting ? 'Please wait...' : isSetup ? 'Create Household Vault' : 'Sign In'}</span>
      </button>
    </form>
  </div>
</main>
