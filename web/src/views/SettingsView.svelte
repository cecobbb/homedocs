<script lang="ts">
  import {
    Cloud,
    ExternalLink,
    HardDrive,
    KeyRound,
    Monitor,
    Moon,
    Plus,
    RefreshCw,
    Sun,
    Tag as TagIcon,
    Trash2,
  } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import { api, ApiError } from '../lib/api';
  import { router } from '../lib/router.svelte';
  import { app, type ThemePref } from '../lib/stores.svelte';
  import type { GDriveStatus } from '../lib/types';

  let gdrive = $state<GDriveStatus | null>(null);
  let loadingDrive = $state(true);
  let migrating = $state(false);
  let disconnecting = $state(false);

  // Settings form
  let warningDaysText = $state('');
  let defaultCurrency = $state('USD');
  let timezone = $state('UTC');
  let savingSettings = $state(false);

  // Category creation
  let newCatName = $state('');
  let newCatType = $state<'document' | 'warranty' | 'both'>('both');
  let newCatColor = $state('#0ea5e9');
  let savingCat = $state(false);

  // Password change
  let currentPassword = $state('');
  let newPassword = $state('');
  let confirmNewPassword = $state('');
  let savingPassword = $state(false);

  const commonTimezones = [
    'UTC',
    'America/New_York',
    'America/Chicago',
    'America/Denver',
    'America/Los_Angeles',
    'Europe/London',
    'Europe/Berlin',
    'Europe/Sofia',
    'Europe/Paris',
    'Asia/Tokyo',
    'Australia/Sydney',
  ];

  onMount(async () => {
    const gdParam = router.searchParams.get('gdrive');
    if (gdParam === 'connected') {
      app.notify('Google Drive connected! Folders created at /HomeDocs/', 'success');
      router.navigate('/settings', true);
    } else if (gdParam === 'error') {
      const msg = router.searchParams.get('msg') || 'Failed to connect Google Drive';
      app.notify(msg, 'error');
      router.navigate('/settings', true);
    }

    syncLocalSettingsForm();
    await loadDriveStatus();
  });

  function syncLocalSettingsForm() {
    warningDaysText = app.settings.defaultWarningDays.join(', ');
    defaultCurrency = app.settings.defaultCurrency;
    timezone = app.settings.timezone;
  }

  async function loadDriveStatus() {
    loadingDrive = true;
    try {
      gdrive = await api.gdriveStatus();
    } catch {
      // handled gracefully
    } finally {
      loadingDrive = false;
    }
  }

  async function connectDrive() {
    try {
      const res = await api.gdriveAuthUrl();
      window.location.href = res.url;
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Unable to start Google Drive OAuth', 'error');
    }
  }

  async function disconnectDrive() {
    disconnecting = true;
    try {
      await api.gdriveDisconnect();
      await loadDriveStatus();
      app.bumpRevision();
      app.notify('Google Drive disconnected (existing Drive files kept intact)', 'info');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Disconnect failed', 'error');
    } finally {
      disconnecting = false;
    }
  }

  async function migrateLocalFiles() {
    migrating = true;
    try {
      const res = await api.gdriveMigrateLocal();
      await loadDriveStatus();
      app.bumpRevision();
      app.notify(`Migrated ${res.migrated} file${res.migrated === 1 ? '' : 's'} to Google Drive`, 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Migration failed', 'error');
    } finally {
      migrating = false;
    }
  }

  async function saveSettings(e: SubmitEvent) {
    e.preventDefault();
    const parsedDays = warningDaysText
      .split(/[\s,]+/)
      .map((s) => parseInt(s, 10))
      .filter((n) => !Number.isNaN(n) && n > 0);
    if (parsedDays.length === 0) {
      app.notify('Enter at least one positive day threshold (e.g. 30, 7, 1)', 'error');
      return;
    }

    savingSettings = true;
    try {
      const updated = await api.updateSettings({
        defaultWarningDays: parsedDays,
        defaultCurrency: defaultCurrency.trim().toUpperCase() || 'USD',
        timezone: timezone.trim() || 'UTC',
      });
      app.settings = updated;
      syncLocalSettingsForm();
      app.bumpRevision();
      app.notify('Settings saved', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to save settings', 'error');
    } finally {
      savingSettings = false;
    }
  }

  async function addCategory(e: SubmitEvent) {
    e.preventDefault();
    if (!newCatName.trim()) return;
    savingCat = true;
    try {
      await api.createCategory({
        name: newCatName.trim(),
        itemType: newCatType,
        color: newCatColor,
      });
      newCatName = '';
      await app.loadReferenceData();
      app.notify('Category added', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to create category', 'error');
    } finally {
      savingCat = false;
    }
  }

  async function removeCategory(id: string) {
    try {
      await api.deleteCategory(id);
      await app.loadReferenceData();
      app.bumpRevision();
      app.notify('Category removed', 'info');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to delete category', 'error');
    }
  }

  async function removeTag(id: string) {
    try {
      await api.deleteTag(id);
      await app.loadReferenceData();
      app.bumpRevision();
      app.notify('Tag removed', 'info');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to delete tag', 'error');
    }
  }

  async function updatePassword(e: SubmitEvent) {
    e.preventDefault();
    if (newPassword.length < 8) {
      app.notify('New password must be at least 8 characters', 'error');
      return;
    }
    if (newPassword !== confirmNewPassword) {
      app.notify('New passwords do not match', 'error');
      return;
    }
    savingPassword = true;
    try {
      await api.changePassword(currentPassword, newPassword);
      currentPassword = '';
      newPassword = '';
      confirmNewPassword = '';
      app.notify('Password updated', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to update password', 'error');
    } finally {
      savingPassword = false;
    }
  }
</script>

<div class="mx-auto max-w-3xl space-y-6">
  <div>
    <h1 class="text-xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">Settings</h1>
    <p class="mt-0.5 text-sm text-zinc-500 dark:text-zinc-400">
      Configure Google Drive storage, global expiration warnings, categories, and security.
    </p>
  </div>

  <!-- Google Drive Storage Card -->
  <section class="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div class="flex items-start gap-3">
        <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-zinc-200 bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-800">
          {#if gdrive?.connected}
            <Cloud class="h-5 w-5 text-emerald-600 dark:text-emerald-400" />
          {:else}
            <HardDrive class="h-5 w-5 text-zinc-500" />
          {/if}
        </span>
        <div>
          <h2 class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">Google Drive File Storage</h2>
          {#if loadingDrive}
            <p class="mt-1 text-xs text-zinc-500">Checking connection...</p>
          {:else if gdrive?.connected}
            <p class="mt-0.5 text-xs text-emerald-700 dark:text-emerald-400">
              Connected as <strong>{gdrive.email || 'Google Account'}</strong> · Files saved to <code class="font-mono-code">/HomeDocs/</code>
            </p>
          {:else if gdrive?.configured}
            <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
              OAuth credentials detected. Connect your Google account to store attachments in Drive.
            </p>
          {:else}
            <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
              Using local disk fallback (<code class="font-mono-code">/data/uploads</code>). Set <code class="font-mono-code">HOMEDOCS_GDRIVE_CLIENT_ID</code> & <code class="font-mono-code">HOMEDOCS_GDRIVE_CLIENT_SECRET</code> to enable Drive.
            </p>
          {/if}
        </div>
      </div>

      {#if !loadingDrive && gdrive}
        <div class="flex flex-wrap items-center gap-2">
          {#if gdrive.connected}
            {#if gdrive.folderLink}
              <a
                href={gdrive.folderLink}
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex items-center gap-1 rounded-lg border border-zinc-200 px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:text-zinc-200 dark:hover:bg-zinc-800"
              >
                <span>Open Folder</span>
                <ExternalLink class="h-3 w-3" />
              </a>
            {/if}
            <button
              type="button"
              disabled={disconnecting}
              onclick={disconnectDrive}
              class="rounded-lg border border-rose-200 px-3 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-50 disabled:opacity-50 dark:border-rose-900 dark:text-rose-400 dark:hover:bg-rose-950/60"
            >
              {disconnecting ? 'Disconnecting...' : 'Disconnect'}
            </button>
          {:else if gdrive.configured}
            <button
              type="button"
              onclick={connectDrive}
              class="rounded-lg bg-zinc-900 px-3.5 py-2 text-xs font-medium text-white hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-200"
            >
              Connect Google Drive
            </button>
          {/if}
        </div>
      {/if}
    </div>

    {#if gdrive && gdrive.connected && gdrive.localPendingCount > 0}
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-200 bg-amber-50/70 px-3.5 py-2.5 text-xs text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
        <span>
          <strong>{gdrive.localPendingCount}</strong> attachment{gdrive.localPendingCount > 1 ? 's were' : ' was'} uploaded locally before Drive was connected.
        </span>
        <button
          type="button"
          disabled={migrating}
          onclick={migrateLocalFiles}
          class="inline-flex items-center gap-1.5 rounded-md bg-amber-900 px-3 py-1.5 font-medium text-white hover:bg-amber-800 disabled:opacity-50 dark:bg-amber-400 dark:text-zinc-950"
        >
          <RefreshCw class="h-3.5 w-3.5 {migrating ? 'animate-spin' : ''}" />
          <span>{migrating ? 'Syncing...' : `Migrate ${gdrive.localPendingCount} file${gdrive.localPendingCount > 1 ? 's' : ''} to Drive`}</span>
        </button>
      </div>
    {/if}

    <details class="mt-4 rounded-lg border border-zinc-200 bg-zinc-50/70 px-3.5 py-2.5 text-xs dark:border-zinc-800 dark:bg-zinc-950/50">
      <summary class="cursor-pointer font-medium text-zinc-700 dark:text-zinc-300">
        How to set up Google Drive OAuth (5-minute guide)
      </summary>
      <ol class="mt-2.5 list-decimal space-y-1.5 pl-4 leading-relaxed text-zinc-600 dark:text-zinc-400">
        <li>Open Google Cloud Console, create a project, and enable the <strong>Google Drive API</strong>.</li>
        <li>Under <strong>OAuth consent screen</strong>, choose External and add the non-sensitive scope <code class="font-mono-code">https://www.googleapis.com/auth/drive.file</code>. Publish the app to <strong>Production</strong> (no verification audit needed for personal <code class="font-mono-code">drive.file</code> use, and avoids 7-day token expiry).</li>
        <li>Create an <strong>OAuth 2.0 Web Application Client ID</strong> with authorized redirect URI <code class="font-mono-code">&lt;HOMEDOCS_BASE_URL&gt;/api/v1/gdrive/callback</code>.</li>
        <li>Set <code class="font-mono-code">HOMEDOCS_GDRIVE_CLIENT_ID</code> and <code class="font-mono-code">HOMEDOCS_GDRIVE_CLIENT_SECRET</code> in your environment and restart HomeDocs.</li>
      </ol>
    </details>
  </section>

  <!-- Expiration Warnings & Appearance -->
  <section class="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
    <h2 class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">Expiration Warnings & Defaults</h2>
    <form onsubmit={saveSettings} class="mt-4 space-y-4">
      <div class="grid gap-4 sm:grid-cols-3">
        <div class="sm:col-span-3">
          <label for="set-warning-days" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
            Default Warning Lead Days
          </label>
          <input
            id="set-warning-days"
            type="text"
            required
            bind:value={warningDaysText}
            aria-describedby="set-warning-help"
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm font-mono-code dark:border-zinc-700 dark:bg-zinc-950"
          />
          <p id="set-warning-help" class="mt-1 text-[11px] text-zinc-500 dark:text-zinc-400">
            Comma-separated days before expiration to trigger Expiring Soon badges (e.g. <code class="font-mono-code">30, 7, 1</code>). Individual items can override this.
          </p>
        </div>

        <div>
          <label for="set-currency" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
            Default Currency
          </label>
          <input
            id="set-currency"
            type="text"
            maxlength="5"
            bind:value={defaultCurrency}
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm uppercase dark:border-zinc-700 dark:bg-zinc-950"
          />
        </div>

        <div class="sm:col-span-2">
          <label for="set-timezone" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
            Timezone
          </label>
          <input
            id="set-timezone"
            list="tz-suggestions"
            type="text"
            bind:value={timezone}
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-950"
          />
          <datalist id="tz-suggestions">
            {#each commonTimezones as tz (tz)}
              <option value={tz}></option>
            {/each}
          </datalist>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-4 border-t border-zinc-100 pt-4 dark:border-zinc-800">
        <div>
          <span class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Appearance</span>
          <div class="mt-1.5 inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-0.5 text-xs dark:border-zinc-700 dark:bg-zinc-950">
            {#each [
              { id: 'system', label: `System (${app.systemDark ? 'dark' : 'light'})`, icon: Monitor },
              { id: 'light', label: 'Light', icon: Sun },
              { id: 'dark', label: 'Dark', icon: Moon },
            ] as opt (opt.id)}
              {@const Icon = opt.icon}
              <button
                type="button"
                aria-pressed={app.themePref === opt.id}
                onclick={() => app.setTheme(opt.id as ThemePref)}
                class="inline-flex items-center gap-1.5 rounded-md px-2.5 py-1.5 font-medium transition-colors {app.themePref ===
                opt.id
                  ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-zinc-100'
                  : 'text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-200'}"
              >
                <Icon class="h-3.5 w-3.5" />
                <span>{opt.label}</span>
              </button>
            {/each}
          </div>
        </div>

        <button
          type="submit"
          disabled={savingSettings}
          class="rounded-lg bg-zinc-900 px-4 py-2 text-xs font-medium text-white hover:bg-zinc-800 disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-200"
        >
          {savingSettings ? 'Saving...' : 'Save Defaults'}
        </button>
      </div>
    </form>
  </section>

  <!-- Categories & Tags -->
  <section class="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
    <h2 class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">Categories & Tags</h2>
    <form onsubmit={addCategory} class="mt-3 flex flex-wrap items-end gap-2">
      <div class="min-w-44 flex-1">
        <label for="cat-name" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">New Category</label>
        <input
          id="cat-name"
          type="text"
          required
          bind:value={newCatName}
          placeholder="e.g. Pets & Vet"
          class="mt-1 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-950"
        />
      </div>
      <div>
        <label for="cat-type" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Type</label>
        <select
          id="cat-type"
          bind:value={newCatType}
          class="mt-1 rounded-lg border border-zinc-200 bg-white px-2.5 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-950"
        >
          <option value="both">Both</option>
          <option value="document">Documents</option>
          <option value="warranty">Warranties</option>
        </select>
      </div>
      <div>
        <label for="cat-color" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Color</label>
        <input
          id="cat-color"
          type="color"
          bind:value={newCatColor}
          class="mt-1 h-[34px] w-12 cursor-pointer rounded-lg border border-zinc-200 bg-white p-0.5 dark:border-zinc-700 dark:bg-zinc-950"
        />
      </div>
      <button
        type="submit"
        disabled={savingCat}
        class="inline-flex items-center gap-1 rounded-lg bg-zinc-900 px-3 py-2 text-xs font-medium text-white hover:bg-zinc-800 disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900"
      >
        <Plus class="h-3.5 w-3.5" />
        <span>Add</span>
      </button>
    </form>

    <div class="mt-4 grid gap-2 sm:grid-cols-2">
      {#each app.categories as cat (cat.id)}
        <div class="flex items-center justify-between rounded-lg border border-zinc-200 px-3 py-2 text-xs dark:border-zinc-800">
          <div class="flex min-w-0 items-center gap-2">
            <span class="h-2.5 w-2.5 shrink-0 rounded-full" style="background-color: {cat.color}"></span>
            <span class="truncate font-medium">{cat.name}</span>
            <span class="rounded bg-zinc-100 px-1.5 py-0.5 text-[10px] text-zinc-500 dark:bg-zinc-800 dark:text-zinc-400">
              {cat.itemType}
            </span>
          </div>
          <div class="flex items-center gap-2">
            <span class="font-mono-code text-zinc-400">{cat.itemCount ?? 0}</span>
            <button
              type="button"
              onclick={() => removeCategory(cat.id)}
              aria-label={`Delete category ${cat.name}`}
              class="text-zinc-400 hover:text-rose-600"
            >
              <Trash2 class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      {/each}
    </div>

    {#if app.tags.length > 0}
      <div class="mt-5 border-t border-zinc-100 pt-4 dark:border-zinc-800">
        <h3 class="flex items-center gap-1.5 text-xs font-medium text-zinc-500 dark:text-zinc-400">
          <TagIcon class="h-3.5 w-3.5" />
          <span>Tags</span>
        </h3>
        <div class="mt-2 flex flex-wrap gap-1.5">
          {#each app.tags as tag (tag.id)}
            <span class="inline-flex items-center gap-1.5 rounded-md border border-zinc-200 px-2 py-1 text-xs dark:border-zinc-800">
              <span>#{tag.name}</span>
              <span class="font-mono-code text-[10px] text-zinc-400">({tag.itemCount ?? 0})</span>
              <button
                type="button"
                onclick={() => removeTag(tag.id)}
                aria-label={`Delete tag ${tag.name}`}
                class="text-zinc-400 hover:text-rose-600"
              >
                ×
              </button>
            </span>
          {/each}
        </div>
      </div>
    {/if}
  </section>

  <!-- Household Password -->
  <section class="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
    <h2 class="flex items-center gap-2 text-sm font-semibold text-zinc-900 dark:text-zinc-100">
      <KeyRound class="h-4 w-4 text-zinc-400" />
      <span>Change Household Password</span>
    </h2>
    <form onsubmit={updatePassword} class="mt-4 grid gap-3 sm:grid-cols-3">
      <div>
        <label for="pw-current" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Current Password</label>
        <input
          id="pw-current"
          type="password"
          required
          autocomplete="current-password"
          bind:value={currentPassword}
          class="mt-1 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-950"
        />
      </div>
      <div>
        <label for="pw-new" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">New Password</label>
        <input
          id="pw-new"
          type="password"
          required
          minlength="8"
          autocomplete="new-password"
          bind:value={newPassword}
          class="mt-1 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-950"
        />
      </div>
      <div>
        <label for="pw-confirm" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Confirm New</label>
        <input
          id="pw-confirm"
          type="password"
          required
          minlength="8"
          autocomplete="new-password"
          bind:value={confirmNewPassword}
          class="mt-1 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-950"
        />
      </div>
      <div class="sm:col-span-3 flex justify-end">
        <button
          type="submit"
          disabled={savingPassword}
          class="rounded-lg border border-zinc-200 bg-white px-3.5 py-2 text-xs font-medium text-zinc-800 hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-100 dark:hover:bg-zinc-700"
        >
          {savingPassword ? 'Updating...' : 'Update Password'}
        </button>
      </div>
    </form>
  </section>
</div>
