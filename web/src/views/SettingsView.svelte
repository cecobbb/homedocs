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
    Sparkles,
    Sun,
    Tag as TagIcon,
    Trash2,
  } from '@lucide/svelte';
  import { onMount } from 'svelte';
  import { api, ApiError } from '../lib/api';
  import { CATEGORY_ICON_LIST } from '../lib/categoryIcons';
  import { suggestCategoryIconKey } from '../lib/categoryMatch';
  import CategoryIcon from '../lib/components/CategoryIcon.svelte';
  import { router } from '../lib/router.svelte';
  import { app, type ThemePref } from '../lib/stores.svelte';
  import type { Category, GDriveStatus } from '../lib/types';

  let gdrive = $state<GDriveStatus | null>(null);
  let loadingDrive = $state(true);
  let migrating = $state(false);
  let disconnecting = $state(false);

  // Settings form
  let warningDaysText = $state('');
  let defaultCurrency = $state('USD');
  let timezone = $state('UTC');
  let savingSettings = $state(false);

  // Category creation & editing
  let newCatName = $state('');
  let newCatType = $state<'document' | 'warranty' | 'both'>('both');
  let newCatColor = $state('#2563eb');
  let newCatIcon = $state('folder');
  let newCatIconTouched = $state(false);
  let savingCat = $state(false);

  $effect(() => {
    if (newCatIconTouched) return;
    const suggested = suggestCategoryIconKey(newCatName);
    newCatIcon = suggested ?? 'folder';
  });
  let editingIconCatId = $state<string | null>(null);
  let updatingCatIconId = $state<string | null>(null);

  // Password change
  let currentPassword = $state('');
  let newPassword = $state('');
  let confirmNewPassword = $state('');
  let savingPassword = $state(false);
  let confirmPwEl: HTMLInputElement | undefined = $state();

  $effect(() => {
    const el = confirmPwEl;
    if (!el) return;
    if (confirmNewPassword && newPassword !== confirmNewPassword) {
      el.setCustomValidity('New passwords do not match.');
    } else {
      el.setCustomValidity('');
    }
  });

  const fallbackTimezones = [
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

  const commonTimezones =
    typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : fallbackTimezones;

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
        icon: newCatIcon,
      });
      newCatName = '';
      newCatIcon = 'folder';
      newCatIconTouched = false;
      await app.loadReferenceData();
      app.notify('Category added', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to create category', 'error');
    } finally {
      savingCat = false;
    }
  }

  async function updateCategoryIcon(cat: Category, iconKey: string) {
    if (updatingCatIconId) return;
    updatingCatIconId = cat.id;
    try {
      await api.updateCategory(cat.id, {
        name: cat.name,
        itemType: cat.itemType,
        color: cat.color,
        icon: iconKey,
      });
      await app.loadReferenceData();
      app.bumpRevision();
      editingIconCatId = null;
      app.notify('Category icon updated', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to update category icon', 'error');
    } finally {
      updatingCatIconId = null;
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
    <h1 class="text-xl font-semibold tracking-tight text-slate-900 dark:text-white">Settings</h1>
    <p class="mt-0.5 text-sm text-slate-500 dark:text-slate-400">
      Configure Google Drive storage, global expiration warnings, categories, and security.
    </p>
  </div>

  <!-- Google Drive Storage Card -->
  <section class="rounded-xl border border-slate-200 bg-white p-5 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div class="flex items-start gap-3">
        <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800">
          {#if gdrive?.connected}
            <Cloud class="h-5 w-5 text-emerald-600 dark:text-emerald-400" />
          {:else}
            <HardDrive class="h-5 w-5 text-blue-600 dark:text-blue-400" />
          {/if}
        </span>
        <div>
          <h2 class="text-sm font-semibold text-slate-900 dark:text-white">Google Drive File Storage</h2>
          {#if loadingDrive}
            <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">Checking connection...</p>
          {:else if gdrive?.connected}
            <p class="mt-0.5 text-xs text-emerald-700 dark:text-emerald-400">
              Connected as <strong>{gdrive.email || 'Google Account'}</strong> · Files saved to <code class="font-mono-code">/HomeDocs/</code>
            </p>
          {:else if gdrive?.configured}
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
              OAuth credentials detected. Connect your Google account to store attachments in Drive.
            </p>
          {:else}
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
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
                class="inline-flex items-center gap-1 rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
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
              class="rounded-lg bg-blue-600 px-3.5 py-2 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
            >
              Connect Google Drive
            </button>
          {/if}
        </div>
      {/if}
    </div>

    {#if gdrive && gdrive.connected && gdrive.localPendingCount > 0}
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-200 bg-amber-50/80 px-3.5 py-2.5 text-xs text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
        <span>
          <strong>{gdrive.localPendingCount}</strong> attachment{gdrive.localPendingCount > 1 ? 's were' : ' was'} uploaded locally before Drive was connected.
        </span>
        <button
          type="button"
          disabled={migrating}
          onclick={migrateLocalFiles}
          class="inline-flex items-center gap-1.5 rounded-md bg-amber-900 px-3 py-1.5 font-medium text-white hover:bg-amber-800 disabled:opacity-50 dark:bg-amber-400 dark:text-slate-950"
        >
          <RefreshCw class="h-3.5 w-3.5 {migrating ? 'motion-safe:animate-spin' : ''}" />
          <span>{migrating ? 'Syncing...' : `Migrate ${gdrive.localPendingCount} file${gdrive.localPendingCount > 1 ? 's' : ''} to Drive`}</span>
        </button>
      </div>
    {/if}

    <details class="mt-4 rounded-lg border border-slate-200 bg-slate-50/70 px-3.5 py-2.5 text-xs dark:border-slate-800 dark:bg-slate-950/50">
      <summary class="cursor-pointer font-medium text-slate-700 dark:text-slate-300">
        How to set up Google Drive OAuth (5-minute guide)
      </summary>
      <ol class="mt-2.5 list-decimal space-y-1.5 pl-4 leading-relaxed text-slate-600 dark:text-slate-400">
        <li>Open Google Cloud Console, create a project, and enable the <strong>Google Drive API</strong>.</li>
        <li>Under <strong>OAuth consent screen</strong>, choose External and add the non-sensitive scope <code class="font-mono-code">https://www.googleapis.com/auth/drive.file</code>. Publish the app to <strong>Production</strong> (no verification audit needed for personal <code class="font-mono-code">drive.file</code> use, and avoids 7-day token expiry).</li>
        <li>Create an <strong>OAuth 2.0 Web Application Client ID</strong> with authorized redirect URI <code class="font-mono-code">&lt;HOMEDOCS_BASE_URL&gt;/api/v1/gdrive/callback</code>.</li>
        <li>Set <code class="font-mono-code">HOMEDOCS_GDRIVE_CLIENT_ID</code> and <code class="font-mono-code">HOMEDOCS_GDRIVE_CLIENT_SECRET</code> in your environment and restart HomeDocs.</li>
      </ol>
    </details>
  </section>

  <!-- AI Document Scanner (Gemini Vision) -->
  <section class="rounded-xl border border-slate-200 bg-white p-5 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
    <div class="flex items-start gap-3">
      <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800">
        <Sparkles class="h-5 w-5 {app.aiScanConfigured ? 'text-blue-600 dark:text-blue-400' : 'text-slate-400'}" />
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 class="text-sm font-semibold text-slate-900 dark:text-white">AI Document Scanner (Gemini Vision)</h2>
          <span
            class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium {app.aiScanConfigured
              ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
              : 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
          >
            {app.aiScanConfigured ? `Active · ${app.aiScanModel || 'gemini-3.8-flash'}` : 'Not configured · Using Local OCR'}
          </span>
        </div>
        <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
          {#if app.aiScanConfigured}
            Gemini Vision AI is enabled for photos and PDFs. You can still switch to private Local OCR per scan.
          {:else}
            Set <code class="font-mono-code">HOMEDOCS_GEMINI_API_KEY</code> on the server to enable high-accuracy AI scanning for photos and PDFs (BG/EN receipts, IDs, warranties).
          {/if}
        </p>
      </div>
    </div>

    <details class="mt-4 rounded-lg border border-slate-200 bg-slate-50/70 px-3.5 py-2.5 text-xs dark:border-slate-800 dark:bg-slate-950/50">
      <summary class="cursor-pointer font-medium text-slate-700 dark:text-slate-300">
        How to get &amp; enable your Gemini API key (Google AI Pro credits)
      </summary>
      <ol class="mt-2.5 list-decimal space-y-1.5 pl-4 leading-relaxed text-slate-600 dark:text-slate-400">
        <li>Sign in to <strong>Google AI Studio</strong> (<code class="font-mono-code">aistudio.google.com</code>) with your Google AI Pro account.</li>
        <li>Click <strong>Claim monthly credits</strong> (if shown) and link a Prepay Cloud Billing account so your $10/month credits cover usage with Paid Tier data privacy.</li>
        <li>Open <strong>API keys</strong> → <strong>Create API key</strong> and copy the key (<code class="font-mono-code">AIza...</code>).</li>
        <li>Run <code class="font-mono-code">fly secrets set HOMEDOCS_GEMINI_API_KEY="AIza..."</code> (or export it locally) and restart HomeDocs.</li>
      </ol>
    </details>
  </section>

  <!-- Expiration Warnings & Appearance -->
  <section class="rounded-xl border border-slate-200 bg-white p-5 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
    <h2 id="settings-defaults-heading" class="text-sm font-semibold text-slate-900 dark:text-white">Expiration Warnings & Defaults</h2>
    <form method="POST" aria-labelledby="settings-defaults-heading" onsubmit={saveSettings} class="mt-4 space-y-4">
      <div class="grid gap-4 sm:grid-cols-3">
        <div class="sm:col-span-3">
          <label for="set-warning-days" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
            Default Warning Lead Days
          </label>
          <input
            id="set-warning-days"
            name="defaultWarningDays"
            type="text"
            required
            bind:value={warningDaysText}
            aria-describedby="set-warning-help"
            class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-mono-code dark:border-slate-700 dark:bg-slate-950"
          />
          <p id="set-warning-help" class="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
            Comma-separated days before expiration to trigger Expiring Soon badges (e.g. <code class="font-mono-code">30, 7, 1</code>). Individual items can override this.
          </p>
        </div>

        <div>
          <label for="set-currency" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
            Default Currency
          </label>
          <input
            id="set-currency"
            name="defaultCurrency"
            type="text"
            maxlength="5"
            autocorrect="off"
            autocapitalize="characters"
            spellcheck="false"
            bind:value={defaultCurrency}
            class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm uppercase dark:border-slate-700 dark:bg-slate-950"
          />
        </div>

        <div class="sm:col-span-2">
          <label for="set-timezone" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
            Timezone
          </label>
          <input
            id="set-timezone"
            name="timezone"
            list="tz-suggestions"
            type="text"
            autocorrect="off"
            autocapitalize="none"
            spellcheck="false"
            enterkeyhint="done"
            bind:value={timezone}
            class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-950"
          />
          <datalist id="tz-suggestions">
            {#each commonTimezones as tz (tz)}
              <option value={tz}></option>
            {/each}
          </datalist>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-4 border-t border-slate-100 pt-4 dark:border-slate-800">
        <div>
          <span class="block text-xs font-medium text-slate-700 dark:text-slate-300">Appearance</span>
          <div class="mt-1.5 inline-flex rounded-lg border border-slate-200 bg-slate-50 p-0.5 text-xs dark:border-slate-700 dark:bg-slate-950">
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
                  ? 'bg-white text-blue-700 shadow-xs dark:bg-slate-800 dark:text-blue-300'
                  : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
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
          class="rounded-lg bg-blue-600 px-4 py-2 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 disabled:opacity-50 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
        >
          {savingSettings ? 'Saving...' : 'Save Defaults'}
        </button>
      </div>
    </form>
  </section>

  <!-- Categories & Tags -->
  <section class="rounded-xl border border-slate-200 bg-white p-5 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
    <h2 id="settings-taxonomy-heading" class="text-sm font-semibold text-slate-900 dark:text-white">Categories & Tags</h2>
    <form method="POST" aria-labelledby="settings-taxonomy-heading" onsubmit={addCategory} class="mt-3 space-y-3">
      <div class="flex flex-wrap items-end gap-2">
        <div class="min-w-44 flex-1">
          <label for="cat-name" class="block text-xs font-medium text-slate-700 dark:text-slate-300">New Category</label>
          <input
            id="cat-name"
            name="categoryName"
            type="text"
            required
            enterkeyhint="done"
            bind:value={newCatName}
            placeholder="e.g. Pets & Vet"
            class="mt-1 block w-full rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm dark:border-slate-700 dark:bg-slate-950"
          />
        </div>
        <div>
          <label for="cat-type" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Type</label>
          <select
            id="cat-type"
            name="categoryType"
            bind:value={newCatType}
            class="mt-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-sm dark:border-slate-700 dark:bg-slate-950"
          >
            <option value="both">Both</option>
            <option value="document">Documents</option>
            <option value="warranty">Warranties</option>
          </select>
        </div>
        <div>
          <label for="cat-color" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Color</label>
          <input
            id="cat-color"
            name="categoryColor"
            type="color"
            bind:value={newCatColor}
            class="mt-1 h-[34px] w-12 cursor-pointer rounded-lg border border-slate-200 bg-white p-0.5 dark:border-slate-700 dark:bg-slate-950"
          />
        </div>
        <button
          type="submit"
          disabled={savingCat}
          class="inline-flex items-center gap-1 rounded-lg bg-blue-600 px-3 py-2 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 disabled:opacity-50 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
        >
          <Plus class="h-3.5 w-3.5" />
          <span>Add</span>
        </button>
      </div>

      <div>
        <span class="block text-xs font-medium text-slate-700 dark:text-slate-300">Icon</span>
        <div role="group" aria-label="Choose category icon" class="mt-1.5 flex flex-wrap gap-1.5">
          {#each CATEGORY_ICON_LIST as opt (opt.key)}
            <button
              type="button"
              aria-pressed={newCatIcon === opt.key}
              aria-label={opt.label}
              title={opt.label}
              onclick={() => {
                newCatIcon = opt.key;
                newCatIconTouched = true;
              }}
              class="inline-flex items-center justify-center rounded-lg p-1 transition-all hover:bg-slate-100 dark:hover:bg-slate-800 {newCatIcon ===
              opt.key
                ? 'bg-blue-50/60 ring-2 ring-blue-600 dark:bg-blue-950/40 dark:ring-blue-400'
                : 'opacity-80 hover:opacity-100'}"
            >
              <CategoryIcon
                category={{ id: opt.key, name: opt.label, itemType: 'both', color: '#64748b', icon: opt.key, createdAt: '' }}
                size="sm"
              />
            </button>
          {/each}
        </div>
      </div>
    </form>

    <div class="mt-4 grid gap-2 sm:grid-cols-2">
      {#each app.categories as cat (cat.id)}
        <div class="rounded-lg border border-slate-200 px-3 py-2 text-xs dark:border-slate-800">
          <div class="flex items-center justify-between gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <button
                type="button"
                aria-label={`Change icon for ${cat.name}`}
                aria-expanded={editingIconCatId === cat.id}
                title="Change category icon"
                onclick={() => (editingIconCatId = editingIconCatId === cat.id ? null : cat.id)}
                class="inline-flex shrink-0 rounded-md p-0.5 transition-all hover:bg-slate-100 dark:hover:bg-slate-800 {editingIconCatId ===
                cat.id
                  ? 'ring-2 ring-blue-600 dark:ring-blue-400'
                  : ''}"
              >
                <CategoryIcon category={cat} size="sm" />
              </button>
              <span class="h-2 w-2 shrink-0 rounded-full" style="background-color: {cat.color}" aria-hidden="true"></span>
              <span class="truncate font-medium">{cat.name}</span>
              <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-500 dark:bg-slate-800 dark:text-slate-400">
                {cat.itemType}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <span class="font-mono-code text-slate-500 dark:text-slate-400">{cat.itemCount ?? 0}</span>
              <button
                type="button"
                onclick={() => removeCategory(cat.id)}
                aria-label={`Delete category ${cat.name}`}
                class="inline-flex min-h-6 min-w-6 items-center justify-center rounded text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
          {#if editingIconCatId === cat.id}
            <div
              role="group"
              aria-label={`Select icon for ${cat.name}`}
              class="mt-2 flex flex-wrap gap-1 border-t border-slate-100 pt-2 dark:border-slate-800"
            >
              {#each CATEGORY_ICON_LIST as opt (opt.key)}
                <button
                  type="button"
                  disabled={updatingCatIconId === cat.id}
                  aria-pressed={cat.icon === opt.key}
                  aria-label={opt.label}
                  title={opt.label}
                  onclick={() => updateCategoryIcon(cat, opt.key)}
                  class="inline-flex items-center justify-center rounded-md p-0.5 transition-all hover:bg-slate-100 disabled:opacity-50 dark:hover:bg-slate-800 {cat.icon ===
                  opt.key
                    ? 'ring-2 ring-blue-600 dark:ring-blue-400'
                    : 'opacity-80 hover:opacity-100'}"
                >
                  <CategoryIcon
                    category={{ id: opt.key, name: opt.label, itemType: 'both', color: '#64748b', icon: opt.key, createdAt: '' }}
                    size="sm"
                  />
                </button>
              {/each}
            </div>
          {/if}
        </div>
      {/each}
    </div>

    {#if app.tags.length > 0}
      <div class="mt-5 border-t border-slate-100 pt-4 dark:border-slate-800">
        <h3 class="flex items-center gap-1.5 text-xs font-medium text-slate-500 dark:text-slate-400">
          <TagIcon class="h-3.5 w-3.5" />
          <span>Tags</span>
        </h3>
        <div class="mt-2 flex flex-wrap gap-1.5">
          {#each app.tags as tag (tag.id)}
            <span class="inline-flex items-center gap-1.5 rounded-md border border-slate-200 px-2 py-1 text-xs dark:border-slate-800">
              <span>#{tag.name}</span>
              <span class="font-mono-code text-[10px] text-slate-500 dark:text-slate-400">({tag.itemCount ?? 0})</span>
              <button
                type="button"
                onclick={() => removeTag(tag.id)}
                aria-label={`Delete tag ${tag.name}`}
                class="inline-flex min-h-6 min-w-6 items-center justify-center rounded text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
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
  <section class="rounded-xl border border-slate-200 bg-white p-5 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
    <h2 id="settings-password-heading" class="flex items-center gap-2 text-sm font-semibold text-slate-900 dark:text-white">
      <KeyRound class="h-4 w-4 text-slate-500 dark:text-slate-400" />
      <span>Change Household Password</span>
    </h2>
    <p id="pw-new-hint" class="mt-1.5 text-[11px] text-slate-500 dark:text-slate-400">
      New password must be at least 8 characters.
    </p>
    <form method="POST" aria-labelledby="settings-password-heading" onsubmit={updatePassword} class="mt-3 grid gap-3 sm:grid-cols-3">
      <div>
        <label for="pw-current" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Current Password</label>
        <input
          id="pw-current"
          name="currentPassword"
          type="password"
          required
          autocomplete="current-password"
          enterkeyhint="next"
          bind:value={currentPassword}
          class="mt-1 block w-full rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm dark:border-slate-700 dark:bg-slate-950"
        />
      </div>
      <div>
        <label for="pw-new" class="block text-xs font-medium text-slate-700 dark:text-slate-300">New Password</label>
        <input
          id="pw-new"
          name="newPassword"
          type="password"
          required
          minlength={8}
          autocomplete="new-password"
          enterkeyhint="next"
          aria-describedby="pw-new-hint"
          bind:value={newPassword}
          class="mt-1 block w-full rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm dark:border-slate-700 dark:bg-slate-950"
        />
      </div>
      <div>
        <label for="pw-confirm" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Confirm New</label>
        <input
          bind:this={confirmPwEl}
          id="pw-confirm"
          name="confirmNewPassword"
          type="password"
          required
          minlength={8}
          autocomplete="new-password"
          enterkeyhint="done"
          bind:value={confirmNewPassword}
          class="mt-1 block w-full rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm dark:border-slate-700 dark:bg-slate-950"
        />
      </div>
      <div class="sm:col-span-3 flex justify-end">
        <button
          type="submit"
          disabled={savingPassword}
          class="rounded-lg border border-slate-200 bg-white px-3.5 py-2 text-xs font-medium text-slate-800 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
        >
          {savingPassword ? 'Updating...' : 'Update Password'}
        </button>
      </div>
    </form>
  </section>
</div>
