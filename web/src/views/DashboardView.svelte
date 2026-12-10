<script lang="ts">
  import {
    AlertTriangle,
    ArrowRight,
    CheckCircle2,
    Clock,
    Cloud,
    Eye,
    FileText,
    HardDrive,
    Plus,
    RefreshCw,
    ShieldCheck,
  } from '@lucide/svelte';
  import { api, ApiError } from '../lib/api';
  import StatusBadge from '../lib/components/StatusBadge.svelte';
  import { formatDate } from '../lib/dates';
  import { router } from '../lib/router.svelte';
  import { app } from '../lib/stores.svelte';
  import type { Attachment, DashboardResponse, Item, ItemType } from '../lib/types';

  interface Props {
    onNewItem: (type?: ItemType) => void;
    onSelectItem: (item: Item) => void;
    onRenewItem: (item: Item) => void;
    onPreviewAttachment: (att: Attachment) => void;
  }

  let { onNewItem, onSelectItem, onRenewItem, onPreviewAttachment }: Props = $props();

  let dashboard = $state<DashboardResponse | null>(null);
  let loading = $state(true);
  let errorMsg = $state('');
  let hasLoadedOnce = false;
  let reqSeq = 0;

  $effect(() => {
    void app.dataRevision;
    loadDashboard();
  });

  async function loadDashboard() {
    const seq = ++reqSeq;
    if (!hasLoadedOnce) loading = true;
    errorMsg = '';
    try {
      const res = await api.dashboard();
      if (seq !== reqSeq) return;
      dashboard = res;
      hasLoadedOnce = true;
    } catch (err) {
      if (seq !== reqSeq) return;
      errorMsg = err instanceof ApiError ? err.message : 'Failed to load dashboard';
    } finally {
      if (seq === reqSeq) loading = false;
    }
  }
</script>

<div class="mx-auto max-w-5xl space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-slate-900 dark:text-white">Dashboard</h1>
      <p class="mt-0.5 text-sm text-slate-500 dark:text-slate-400">
        Track upcoming document renewals and warranty expirations at a glance.
      </p>
    </div>
    <div class="flex items-center gap-2">
      <button
        type="button"
        onclick={() => onNewItem('document')}
        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:border-blue-200 hover:bg-blue-50/50 hover:text-blue-700 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-200 dark:hover:border-blue-800 dark:hover:bg-blue-950/40 dark:hover:text-blue-300"
      >
        <Plus class="h-3.5 w-3.5" />
        <span>Document</span>
      </button>
      <button
        type="button"
        onclick={() => onNewItem('warranty')}
        class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-medium text-white shadow-xs shadow-blue-600/20 transition-colors hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
      >
        <Plus class="h-3.5 w-3.5" />
        <span>Warranty</span>
      </button>
    </div>
  </div>

  {#if errorMsg}
    <div role="alert" class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200">
      {errorMsg}
    </div>
  {/if}

  {#if loading}
    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {#each [1, 2, 3, 4] as n (n)}
        <div class="h-24 motion-safe:animate-pulse rounded-xl border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900"></div>
      {/each}
    </div>
  {:else if dashboard}
    <!-- Alert Banner -->
    {#if dashboard.summary.expired > 0 || dashboard.summary.expiringSoon > 0}
      <div
        role="status"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border px-4 py-3 text-sm {dashboard.summary
          .expired > 0
          ? 'border-rose-200 bg-rose-50/80 text-rose-900 dark:border-rose-900/70 dark:bg-rose-950/40 dark:text-rose-200'
          : 'border-amber-200 bg-amber-50/80 text-amber-900 dark:border-amber-900/70 dark:bg-amber-950/40 dark:text-amber-200'}"
      >
        <div class="flex items-center gap-2.5">
          <AlertTriangle class="h-4 w-4 shrink-0" />
          <span>
            {#if dashboard.summary.expired > 0}
              <strong>{dashboard.summary.expired}</strong> expired item{dashboard.summary.expired > 1 ? 's' : ''}
            {/if}
            {#if dashboard.summary.expired > 0 && dashboard.summary.expiringSoon > 0}
              {' and '}
            {/if}
            {#if dashboard.summary.expiringSoon > 0}
              <strong>{dashboard.summary.expiringSoon}</strong> expiring within your warning window
            {/if}
            .
          </span>
        </div>
        <button
          type="button"
          onclick={() => router.navigate('/items')}
          class="inline-flex items-center gap-1 text-xs font-semibold underline underline-offset-4 hover:opacity-80"
        >
          <span>View all items</span>
          <ArrowRight class="h-3.5 w-3.5" />
        </button>
      </div>
    {/if}

    <!-- 4 KPI Cards -->
    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
        <div class="flex items-center justify-between text-xs font-medium text-slate-500 dark:text-slate-400">
          <span>Expired</span>
          <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-rose-50 text-rose-600 dark:bg-rose-950/60 dark:text-rose-400">
            <AlertTriangle class="h-4 w-4" />
          </span>
        </div>
        <p class="mt-2 font-mono-code text-2xl font-semibold text-slate-900 dark:text-white">
          {dashboard.summary.expired}
        </p>
        <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">Needs renewal or archiving</p>
      </div>

      <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
        <div class="flex items-center justify-between text-xs font-medium text-slate-500 dark:text-slate-400">
          <span>Expiring Soon</span>
          <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-amber-50 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400">
            <Clock class="h-4 w-4" />
          </span>
        </div>
        <p class="mt-2 font-mono-code text-2xl font-semibold text-slate-900 dark:text-white">
          {dashboard.summary.expiringSoon}
        </p>
        <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">Inside warning lead window</p>
      </div>

      <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
        <div class="flex items-center justify-between text-xs font-medium text-slate-500 dark:text-slate-400">
          <span>Active Items</span>
          <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400">
            <CheckCircle2 class="h-4 w-4" />
          </span>
        </div>
        <p class="mt-2 font-mono-code text-2xl font-semibold text-slate-900 dark:text-white">
          {dashboard.summary.totalActive}
        </p>
        <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
          {dashboard.summary.documentsActive} docs · {dashboard.summary.warrantiesActive} warranties
        </p>
      </div>

      <a
        href="/settings"
        onclick={(e) => {
          e.preventDefault();
          router.navigate('/settings');
        }}
        class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs transition-colors hover:border-blue-300 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-blue-700"
      >
        <div class="flex items-center justify-between text-xs font-medium text-slate-500 dark:text-slate-400">
          <span>File Storage</span>
          {#if dashboard.gdrive.connected}
            <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400">
              <Cloud class="h-4 w-4" />
            </span>
          {:else}
            <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-blue-50 text-blue-600 dark:bg-blue-950/60 dark:text-blue-400">
              <HardDrive class="h-4 w-4" />
            </span>
          {/if}
        </div>
        <p class="mt-2 text-sm font-semibold text-slate-900 dark:text-white">
          {dashboard.gdrive.connected ? 'Google Drive' : 'Local Fallback'}
        </p>
        <p class="mt-1 truncate text-xs text-slate-500 dark:text-slate-400">
          {#if dashboard.gdrive.connected}
            {dashboard.gdrive.email || 'Connected'}
          {:else if dashboard.gdrive.localPendingCount > 0}
            {dashboard.gdrive.localPendingCount} local file{dashboard.gdrive.localPendingCount > 1 ? 's' : ''} ready to sync
          {:else}
            Connect Drive in Settings →
          {/if}
        </p>
      </a>
    </div>

    {#if dashboard.summary.totalActive === 0}
      <!-- Empty state -->
      <div class="rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-12 text-center dark:border-slate-800 dark:bg-slate-900">
        <p class="text-base font-semibold text-slate-900 dark:text-white">Your vault is ready</p>
        <p class="mx-auto mt-1.5 max-w-md text-sm text-slate-500 dark:text-slate-400">
          Start tracking passports, insurance policies, contracts, and product warranties with automatic expiration alerts and Google Drive storage.
        </p>
        <div class="mt-5 flex flex-wrap items-center justify-center gap-3">
          <button
            type="button"
            onclick={() => onNewItem('document')}
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:border-blue-200 hover:bg-blue-50/50 hover:text-blue-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-blue-800 dark:hover:text-blue-300"
          >
            <FileText class="h-4 w-4" />
            <span>Add First Document</span>
          </button>
          <button
            type="button"
            onclick={() => onNewItem('warranty')}
            class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
          >
            <ShieldCheck class="h-4 w-4" />
            <span>Add First Warranty</span>
          </button>
        </div>
      </div>
    {:else}
      <!-- Expiration Timeline Sections -->
      {#snippet timelineGroup(heading: string, items: Item[], emptyLabel?: string)}
        {#if items.length > 0 || emptyLabel}
          <section class="rounded-xl border border-slate-200 bg-white shadow-2xs dark:border-slate-800 dark:bg-slate-900">
            <div class="flex items-center justify-between border-b border-slate-200 px-4 py-3 dark:border-slate-800">
              <h2 class="text-sm font-semibold text-slate-900 dark:text-white">{heading}</h2>
              <span class="font-mono-code text-xs text-slate-500 dark:text-slate-400">{items.length}</span>
            </div>
            {#if items.length === 0}
              <p class="px-4 py-6 text-center text-xs text-slate-500 dark:text-slate-400">{emptyLabel}</p>
            {:else}
              <ul class="divide-y divide-slate-100 dark:divide-slate-800">
                {#each items as item (item.id)}
                  <li class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 transition-colors hover:bg-slate-50/80 dark:hover:bg-slate-800/40">
                    <button
                      type="button"
                      onclick={() => onSelectItem(item)}
                      class="flex min-w-0 flex-1 items-center gap-3 text-left"
                    >
                      <span
                        class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border {item.type ===
                        'document'
                          ? 'border-blue-100 bg-blue-50/80 text-blue-600 dark:border-blue-900/60 dark:bg-blue-950/40 dark:text-blue-400'
                          : 'border-amber-100 bg-amber-50/80 text-amber-600 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-400'}"
                      >
                        {#if item.type === 'document'}
                          <FileText class="h-4 w-4" />
                        {:else}
                          <ShieldCheck class="h-4 w-4" />
                        {/if}
                      </span>
                      <div class="min-w-0">
                        <div class="flex items-center gap-2">
                          <span class="truncate text-sm font-medium text-slate-900 dark:text-white">
                            {item.title}
                          </span>
                          {#if item.category}
                            <span class="hidden items-center gap-1 rounded bg-slate-100 px-1.5 py-0.5 text-[11px] text-slate-600 dark:bg-slate-800 dark:text-slate-400 sm:inline-flex">
                              <span class="h-1.5 w-1.5 rounded-full" style="background-color: {item.category.color}" aria-hidden="true"></span>
                              {item.category.name}
                            </span>
                          {/if}
                        </div>
                        <p class="mt-0.5 truncate text-xs text-slate-500 dark:text-slate-400">
                          {item.issuer || item.brand || item.vendor || (item.type === 'document' ? 'Document' : 'Warranty')}
                          {#if item.expiresAt}
                            · Expires <time datetime={item.expiresAt}>{formatDate(item.expiresAt)}</time>
                          {/if}
                        </p>
                      </div>
                    </button>

                    <div class="flex items-center gap-2">
                      <StatusBadge status={item.computedStatus} daysRemaining={item.daysRemaining} />
                      {#if (item.attachments?.length ?? 0) > 0}
                        <button
                          type="button"
                          title={`Preview ${item.attachments[0].fileName}`}
                          aria-label={`Preview attachment for ${item.title}`}
                          onclick={() => onPreviewAttachment(item.attachments[0])}
                          class="rounded-lg border border-slate-200 p-1.5 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                        >
                          <Eye class="h-3.5 w-3.5" />
                        </button>
                      {/if}
                      {#if item.computedStatus === 'expired' || item.computedStatus === 'expiring_soon'}
                        <button
                          type="button"
                          title="Mark as Renewed"
                          aria-label={`Renew ${item.title}`}
                          onclick={() => onRenewItem(item)}
                          class="inline-flex items-center gap-1 rounded-lg border border-blue-200 bg-blue-50/40 px-2.5 py-1 text-xs font-medium text-blue-700 hover:bg-blue-50 dark:border-blue-800/80 dark:bg-blue-950/30 dark:text-blue-300 dark:hover:bg-blue-950/60"
                        >
                          <RefreshCw class="h-3 w-3" />
                          <span class="hidden sm:inline">Renew</span>
                        </button>
                      {/if}
                    </div>
                  </li>
                {/each}
              </ul>
            {/if}
          </section>
        {/if}
      {/snippet}

      {@render timelineGroup('Expired', dashboard.expired)}
      {@render timelineGroup('Expiring Soon', dashboard.expiringSoon)}
      {@render timelineGroup(
        'Coming Up Next',
        dashboard.upcoming,
        dashboard.expired.length === 0 && dashboard.expiringSoon.length === 0
          ? 'No dated expirations coming up — all items are Lifetime.'
          : undefined,
      )}
    {/if}
  {/if}
</div>
