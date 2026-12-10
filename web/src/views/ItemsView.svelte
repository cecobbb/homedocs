<script lang="ts">
  import { Eye, FileText, Paperclip, Plus, Search, ShieldCheck } from '@lucide/svelte';
  import { api, ApiError } from '../lib/api';
  import StatusBadge from '../lib/components/StatusBadge.svelte';
  import { formatDate } from '../lib/dates';
  import { app } from '../lib/stores.svelte';
  import type { Attachment, Item, ItemType } from '../lib/types';

  interface Props {
    viewMode: 'all' | 'document' | 'warranty' | 'archived';
    onNewItem: (type?: ItemType) => void;
    onSelectItem: (item: Item) => void;
    onPreviewAttachment: (att: Attachment) => void;
  }

  let { viewMode, onNewItem, onSelectItem, onPreviewAttachment }: Props = $props();

  let searchInputEl: HTMLInputElement | undefined = $state();
  let items = $state<Item[]>([]);
  let loading = $state(true);
  let errorMsg = $state('');

  let query = $state('');
  let debouncedQuery = $state('');
  let typeFilter = $state<string>('');
  let statusFilter = $state<string>('');
  let categoryFilter = $state<string>('');
  let tagFilter = $state<string>('');
  let sortBy = $state('expires_asc');

  let debounceTimer: ReturnType<typeof setTimeout> | undefined;
  let reqSeq = 0;

  $effect(() => {
    // Reset type/status filters when switching top-level route view
    void viewMode;
    typeFilter = '';
    statusFilter = '';
    categoryFilter = '';
    tagFilter = '';
  });

  $effect(() => {
    const q = query;
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      debouncedQuery = q.trim();
    }, 180);
    return () => clearTimeout(debounceTimer);
  });

  $effect(() => {
    void app.dataRevision;
    const effectiveType =
      viewMode === 'document' ? 'document' : viewMode === 'warranty' ? 'warranty' : typeFilter;
    const effectiveStatus = viewMode === 'archived' ? 'archived' : statusFilter;

    loadItems({
      type: effectiveType || undefined,
      status: effectiveStatus || undefined,
      category_id: categoryFilter || undefined,
      tag: tagFilter || undefined,
      q: debouncedQuery || undefined,
      sort: sortBy,
    });
  });

  // Global keyboard shortcut `/` or Cmd/Ctrl+K to focus search
  $effect(() => {
    function onKeydown(e: KeyboardEvent) {
      if (document.querySelector('dialog[open]')) return;
      const target = e.target as HTMLElement | null;
      const isEditable =
        target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable);

      if ((e.key === '/' && !isEditable) || ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k')) {
        e.preventDefault();
        searchInputEl?.focus();
      }
    }
    window.addEventListener('keydown', onKeydown);
    return () => window.removeEventListener('keydown', onKeydown);
  });

  async function loadItems(params: Record<string, string | undefined>) {
    const seq = ++reqSeq;
    loading = true;
    errorMsg = '';
    try {
      const res = await api.listItems(params);
      if (seq !== reqSeq) return;
      items = res.items ?? [];
    } catch (err) {
      if (seq !== reqSeq) return;
      errorMsg = err instanceof ApiError ? err.message : 'Failed to load items';
    } finally {
      if (seq === reqSeq) loading = false;
    }
  }

  const pageTitle = $derived.by(() => {
    switch (viewMode) {
      case 'document':
        return 'Documents';
      case 'warranty':
        return 'Warranties';
      case 'archived':
        return 'Archived Items';
      default:
        return 'All Items';
    }
  });
</script>

<div class="mx-auto max-w-5xl space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-slate-900 dark:text-white">{pageTitle}</h1>
      <p class="mt-0.5 text-sm text-slate-500 dark:text-slate-400">
        {#if viewMode === 'archived'}
          Past documents, expired warranties, and replaced renewals.
        {:else}
          Search across titles, issuers, serial numbers, and tags. Press <kbd class="rounded border border-slate-300 px-1 py-0.5 font-mono-code text-[11px] dark:border-slate-700">/</kbd> to search.
        {/if}
      </p>
    </div>
    {#if viewMode !== 'archived'}
      <button
        type="button"
        onclick={() => onNewItem(viewMode === 'warranty' ? 'warranty' : 'document')}
        class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3.5 py-2 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
      >
        <Plus class="h-3.5 w-3.5" />
        <span>New {viewMode === 'warranty' ? 'Warranty' : viewMode === 'document' ? 'Document' : 'Item'}</span>
      </button>
    {/if}
  </div>

  <!-- Search & Filters -->
  <search class="rounded-xl border border-slate-200 bg-white p-3 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
    <div class="flex flex-wrap items-center gap-2.5">
      <div class="relative min-w-52 flex-1">
        <label for="items-search" class="sr-only">Search items</label>
        <Search class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
        <input
          bind:this={searchInputEl}
          id="items-search"
          type="search"
          bind:value={query}
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="search"
          placeholder="Search title, issuer, doc #, serial..."
          class="block w-full rounded-lg border border-slate-200 bg-slate-50 py-2 pr-3 pl-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:bg-white dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder:text-slate-500 dark:focus:border-blue-400 dark:focus:bg-slate-900"
        />
      </div>

      {#if viewMode === 'all' || viewMode === 'archived'}
        <div
          role="group"
          aria-label="Filter by type"
          class="flex items-center rounded-lg border border-slate-200 bg-slate-50 p-0.5 text-xs dark:border-slate-700 dark:bg-slate-950"
        >
          {#each [
            { val: '', label: 'All' },
            { val: 'document', label: 'Documents' },
            { val: 'warranty', label: 'Warranties' },
          ] as opt (opt.val)}
            <button
              type="button"
              aria-pressed={typeFilter === opt.val}
              onclick={() => (typeFilter = opt.val)}
              class="rounded-md px-2.5 py-1.5 font-medium transition-colors {typeFilter === opt.val
                ? 'bg-white text-blue-700 shadow-xs dark:bg-slate-800 dark:text-blue-300'
                : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
            >
              {opt.label}
            </button>
          {/each}
        </div>
      {/if}

      {#if viewMode !== 'archived'}
        <div>
          <label for="filter-status" class="sr-only">Filter by status</label>
          <select
            id="filter-status"
            bind:value={statusFilter}
            class="rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-200"
          >
            <option value="">All Statuses</option>
            <option value="expired">Expired</option>
            <option value="expiring_soon">Expiring Soon</option>
            <option value="active">Active</option>
            <option value="no_expiry">Lifetime</option>
          </select>
        </div>
      {/if}

      <div>
        <label for="filter-category" class="sr-only">Filter by category</label>
        <select
          id="filter-category"
          bind:value={categoryFilter}
          class="rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-200"
        >
          <option value="">All Categories</option>
          {#each app.categories as cat (cat.id)}
            <option value={cat.id}>{cat.name}</option>
          {/each}
        </select>
      </div>

      {#if app.tags.length > 0}
        <div>
          <label for="filter-tag" class="sr-only">Filter by tag</label>
          <select
            id="filter-tag"
            bind:value={tagFilter}
            class="rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-200"
          >
            <option value="">All Tags</option>
            {#each app.tags as t (t.id)}
              <option value={t.name}>#{t.name}</option>
            {/each}
          </select>
        </div>
      {/if}

      <div>
        <label for="filter-sort" class="sr-only">Sort order</label>
        <select
          id="filter-sort"
          bind:value={sortBy}
          class="rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-200"
        >
          <option value="expires_asc">Soonest Expiry</option>
          <option value="expires_desc">Latest Expiry</option>
          <option value="updated_desc">Recently Updated</option>
          <option value="title_asc">Title A–Z</option>
        </select>
      </div>
    </div>
  </search>

  {#if errorMsg}
    <div role="alert" class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200">
      {errorMsg}
    </div>
  {/if}

  {#if loading}
    <div class="space-y-2">
      {#each [1, 2, 3] as n (n)}
        <div class="h-14 motion-safe:animate-pulse rounded-xl border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900"></div>
      {/each}
    </div>
  {:else if items.length === 0}
    <div class="rounded-xl border border-dashed border-slate-300 bg-white px-6 py-10 text-center dark:border-slate-800 dark:bg-slate-900">
      <p class="text-sm font-medium text-slate-900 dark:text-white">No items match your filters</p>
      <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
        Try clearing your search or add a new document or warranty.
      </p>
    </div>
  {:else}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div
      tabindex="0"
      role="region"
      aria-labelledby="items-table-caption"
      class="table-wrapper max-h-[75vh] overflow-y-auto rounded-xl border border-slate-200 bg-white shadow-2xs dark:border-slate-800 dark:bg-slate-900"
    >
      <table class="items-table w-full border-separate border-spacing-0 text-left text-sm">
        <caption id="items-table-caption" class="sr-only">{pageTitle} list</caption>
        <thead class="sticky top-0 z-10 bg-slate-50/95 text-xs font-medium text-slate-500 backdrop-blur-xs dark:bg-slate-950/95 dark:text-slate-400">
          <tr>
            <th scope="col" class="border-b border-slate-200 px-4 py-2.5 dark:border-slate-800">Item</th>
            <th scope="col" class="border-b border-slate-200 px-4 py-2.5 dark:border-slate-800">Category</th>
            <th scope="col" class="border-b border-slate-200 px-4 py-2.5 dark:border-slate-800">Expires</th>
            <th scope="col" class="border-b border-slate-200 px-4 py-2.5 dark:border-slate-800">Status</th>
            <th scope="col" class="border-b border-slate-200 px-4 py-2.5 text-right dark:border-slate-800">Files</th>
          </tr>
        </thead>
        <tbody>
          {#each items as item (item.id)}
            <tr class="transition-colors hover:bg-slate-50/80 dark:hover:bg-slate-800/40">
              <th scope="row" class="border-b border-slate-100 px-4 py-3 font-normal dark:border-slate-800">
                <button
                  type="button"
                  onclick={() => onSelectItem(item)}
                  class="flex w-full items-center gap-3 text-left"
                >
                  <span
                    class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border {item.type ===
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
                    <p class="truncate font-medium text-slate-900 dark:text-white">{item.title}</p>
                    <p class="truncate text-xs text-slate-500 dark:text-slate-400">
                      {item.issuer || item.brand || item.vendor || item.type}
                      {#if (item.tags?.length ?? 0) > 0}
                        · {item.tags.map((t) => `#${t.name}`).join(' ')}
                      {/if}
                    </p>
                  </div>
                </button>
              </th>
              <td class="border-b border-slate-100 px-4 py-3 text-xs text-slate-600 dark:border-slate-800 dark:text-slate-300" data-label="Category">
                {#if item.category}
                  <span class="inline-flex items-center gap-1.5">
                    <span class="h-2 w-2 rounded-full" style="background-color: {item.category.color}" aria-hidden="true"></span>
                    {item.category.name}
                  </span>
                {:else}
                  <span class="text-slate-500 dark:text-slate-400">—</span>
                {/if}
              </td>
              <td class="border-b border-slate-100 px-4 py-3 font-mono-code text-xs text-slate-600 dark:border-slate-800 dark:text-slate-300" data-label="Expires">
                {#if item.expiresAt}
                  <time datetime={item.expiresAt}>{formatDate(item.expiresAt)}</time>
                {:else}
                  —
                {/if}
              </td>
              <td class="border-b border-slate-100 px-4 py-3 dark:border-slate-800" data-label="Status">
                <StatusBadge status={item.computedStatus} daysRemaining={item.daysRemaining} compact />
              </td>
              <td class="border-b border-slate-100 px-4 py-3 text-right dark:border-slate-800" data-label="Files">
                {#if (item.attachments?.length ?? 0) > 0}
                  <button
                    type="button"
                    onclick={() => onPreviewAttachment(item.attachments[0])}
                    title={`Preview ${item.attachments[0].fileName}`}
                    aria-label={`Preview ${item.attachments[0].fileName} (${item.attachmentCount} ${item.attachmentCount === 1 ? 'file' : 'files'})`}
                    class="inline-flex items-center gap-1 rounded-md border border-slate-200 px-2 py-1 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                  >
                    <Eye class="h-3 w-3" />
                    <span>{item.attachmentCount}</span>
                  </button>
                {:else}
                  <span class="inline-flex items-center gap-1 text-xs text-slate-500 dark:text-slate-400">
                    <Paperclip class="h-3 w-3" />
                    <span>0</span>
                  </span>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</div>

<style>
  .items-table tbody tr:last-child th,
  .items-table tbody tr:last-child td {
    border-bottom: 0;
  }

  @container (width < 640px) {
    .items-table,
    .items-table thead,
    .items-table tbody,
    .items-table tr,
    .items-table th,
    .items-table td {
      display: block;
    }

    .items-table thead {
      display: none;
    }

    .items-table tbody tr {
      padding: 0.75rem 1rem;
      border-bottom: 1px solid light-dark(#f1f5f9, #1e293b);
    }

    .items-table tbody tr:last-child {
      border-bottom: 0;
    }

    .items-table tbody th {
      border-bottom: 0;
      padding: 0 0 0.5rem 0;
    }

    .items-table tbody td {
      display: flex;
      align-items: center;
      justify-content: space-between;
      border-bottom: 0;
      padding: 0.25rem 0;
      text-align: right;
    }

    .items-table tbody td::before {
      content: attr(data-label);
      font-size: 0.75rem;
      color: light-dark(#64748b, #94a3b8);
      font-weight: 500;
    }
  }
</style>
