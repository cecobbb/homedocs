<script lang="ts">
  import {
    Archive,
    ArchiveRestore,
    Cloud,
    Download,
    ExternalLink,
    Eye,
    FileText,
    HardDrive,
    History,
    Paperclip,
    Pencil,
    RefreshCw,
    ShieldCheck,
    Trash2,
    Upload,
    X,
  } from '@lucide/svelte';
  import { api, ApiError } from '../api';
  import { formatBytes, formatDate, formatPrice } from '../dates';
  import { app } from '../stores.svelte';
  import type { Attachment, Item } from '../types';
  import StatusBadge from './StatusBadge.svelte';

  interface Props {
    item: Item | null;
    onClose: () => void;
    onEdit: (item: Item) => void;
    onRenew: (item: Item) => void;
    onPreview: (att: Attachment) => void;
    onSelectRelated: (id: string) => void;
    onRequestDeleteItem: (item: Item) => void;
    onRequestDeleteAttachment: (att: Attachment) => void;
    onItemUpdated: (item: Item) => void;
  }

  let {
    item,
    onClose,
    onEdit,
    onRenew,
    onPreview,
    onSelectRelated,
    onRequestDeleteItem,
    onRequestDeleteAttachment,
    onItemUpdated,
  }: Props = $props();

  let dialogEl: HTMLDialogElement | undefined = $state();
  let pressedOutside = false;
  let uploading = $state(false);
  let togglingArchive = $state(false);

  $effect(() => {
    const el = dialogEl;
    if (!el) return;
    if (item && !el.open) {
      el.showModal();
    } else if (!item && el.open) {
      el.close();
    }
  });

  async function handleQuickUpload(files: FileList | null) {
    if (!item || !files || files.length === 0) return;
    uploading = true;
    try {
      for (const f of Array.from(files)) {
        await api.uploadAttachment(item.id, f);
      }
      const refreshed = await api.getItem(item.id);
      onItemUpdated(refreshed);
      app.bumpRevision();
      app.notify('Attachment uploaded', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Upload failed', 'error');
    } finally {
      uploading = false;
    }
  }

  async function handleToggleArchive() {
    if (!item || togglingArchive) return;
    togglingArchive = true;
    try {
      const updated = await api.archiveItem(item.id, item.status !== 'archived');
      onItemUpdated(updated);
      app.bumpRevision();
      app.notify(updated.status === 'archived' ? 'Item archived' : 'Item restored', 'success');
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to update status', 'error');
    } finally {
      togglingArchive = false;
    }
  }

  function isOutside(e: PointerEvent, el: HTMLDialogElement): boolean {
    const r = el.getBoundingClientRect();
    return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
  }

  function handlePointerDown(e: PointerEvent) {
    if (!dialogEl || 'closedBy' in HTMLDialogElement.prototype) return;
    pressedOutside = isOutside(e, dialogEl);
  }

  function handlePointerUp(e: PointerEvent) {
    if (!dialogEl || 'closedBy' in HTMLDialogElement.prototype) return;
    if (pressedOutside && isOutside(e, dialogEl)) {
      dialogEl.close();
    }
    pressedOutside = false;
  }

  function handleClose() {
    if (dialogEl) dialogEl.returnValue = '';
    if (item) onClose();
  }
</script>

<!-- svelte-ignore a11y_autofocus -->
<dialog
  bind:this={dialogEl}
  aria-labelledby="detail-drawer-title"
  closedby="any"
  onclose={handleClose}
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  class="my-0 mr-0 ml-auto h-dvh max-h-dvh w-full max-w-xl border-l border-zinc-200 bg-white p-0 text-zinc-900 shadow-2xl dark:border-zinc-800 dark:bg-zinc-950 dark:text-zinc-100"
>
  {#if item}
    <div class="flex h-full flex-col">
      <header class="flex items-start justify-between gap-3 border-b border-zinc-200 px-5 py-4 dark:border-zinc-800">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <span class="inline-flex items-center gap-1 rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium capitalize text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
              {#if item.type === 'document'}
                <FileText class="h-3 w-3" />
              {:else}
                <ShieldCheck class="h-3 w-3" />
              {/if}
              {item.type}
            </span>
            {#if item.category}
              <span class="inline-flex items-center gap-1.5 rounded-md border border-zinc-200 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:border-zinc-800 dark:text-zinc-400">
                <span class="h-1.5 w-1.5 rounded-full" style="background-color: {item.category.color}"></span>
                {item.category.name}
              </span>
            {/if}
            <StatusBadge status={item.computedStatus} daysRemaining={item.daysRemaining} />
          </div>
          <h1 id="detail-drawer-title" class="mt-2 text-lg font-semibold tracking-tight">{item.title}</h1>
        </div>
        <button
          type="button"
          autofocus
          onclick={() => dialogEl?.close()}
          aria-label="Close details"
          class="rounded-lg p-1.5 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
        >
          <X class="h-4 w-4" />
        </button>
      </header>

      <div class="flex-1 space-y-6 overflow-y-auto px-5 py-5">
        <!-- Quick Actions -->
        <div class="flex flex-wrap gap-2">
          {#if item.status !== 'archived'}
            <button
              type="button"
              onclick={() => onRenew(item)}
              class="inline-flex items-center gap-1.5 rounded-lg bg-zinc-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-200"
            >
              <RefreshCw class="h-3.5 w-3.5" />
              <span>Mark as Renewed</span>
            </button>
          {/if}
          <button
            type="button"
            onclick={() => onEdit(item)}
            class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-200 px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:text-zinc-200 dark:hover:bg-zinc-800"
          >
            <Pencil class="h-3.5 w-3.5" />
            <span>Edit</span>
          </button>
          <button
            type="button"
            disabled={togglingArchive}
            onclick={handleToggleArchive}
            class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-200 px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:text-zinc-200 dark:hover:bg-zinc-800"
          >
            {#if item.status === 'archived'}
              <ArchiveRestore class="h-3.5 w-3.5" />
              <span>Restore</span>
            {:else}
              <Archive class="h-3.5 w-3.5" />
              <span>Archive</span>
            {/if}
          </button>
          <button
            type="button"
            onclick={() => onRequestDeleteItem(item)}
            class="ml-auto inline-flex items-center gap-1.5 rounded-lg border border-rose-200 px-3 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 dark:hover:bg-rose-950/60"
          >
            <Trash2 class="h-3.5 w-3.5" />
            <span>Delete</span>
          </button>
        </div>

        <!-- Expiration & Metadata Grid -->
        <dl class="grid grid-cols-2 gap-x-4 gap-y-4 rounded-xl border border-zinc-200 bg-zinc-50/70 p-4 text-sm dark:border-zinc-800 dark:bg-zinc-900/40">
          <div>
            <dt class="text-xs text-zinc-500 dark:text-zinc-400">Expiration Date</dt>
            <dd class="mt-0.5 font-medium">{item.expiresAt ? formatDate(item.expiresAt) : 'No Expiry (Lifetime)'}</dd>
          </div>
          <div>
            <dt class="text-xs text-zinc-500 dark:text-zinc-400">Warning Schedule</dt>
            <dd class="mt-0.5 font-mono-code text-xs font-medium">
              {item.effectiveWarningDays.map((d) => `${d}d`).join(', ')}
              {#if item.warningDays?.length}
                <span class="text-zinc-400">(custom)</span>
              {/if}
            </dd>
          </div>

          {#if item.type === 'document'}
            {#if item.issuer}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Issuer</dt>
                <dd class="mt-0.5 font-medium">{item.issuer}</dd>
              </div>
            {/if}
            {#if item.docNumber}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Document #</dt>
                <dd class="mt-0.5 font-mono-code text-xs font-medium">{item.docNumber}</dd>
              </div>
            {/if}
            {#if item.issuedAt}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Issued Date</dt>
                <dd class="mt-0.5 font-medium">{formatDate(item.issuedAt)}</dd>
              </div>
            {/if}
            {#if item.renewalUrl}
              <div class="col-span-2">
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Renewal Link</dt>
                <dd class="mt-0.5 truncate">
                  <a
                    href={item.renewalUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center gap-1 text-xs font-medium text-blue-600 hover:underline dark:text-blue-400"
                  >
                    <span>{item.renewalUrl}</span>
                    <ExternalLink class="h-3 w-3" />
                  </a>
                </dd>
              </div>
            {/if}
          {:else}
            {#if item.brand}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Brand / Model</dt>
                <dd class="mt-0.5 font-medium">{item.brand}</dd>
              </div>
            {/if}
            {#if item.serialNumber}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Serial Number</dt>
                <dd class="mt-0.5 font-mono-code text-xs font-medium">{item.serialNumber}</dd>
              </div>
            {/if}
            {#if item.vendor}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Store / Vendor</dt>
                <dd class="mt-0.5 font-medium">{item.vendor}</dd>
              </div>
            {/if}
            {#if item.purchasedAt}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Purchase Date</dt>
                <dd class="mt-0.5 font-medium">
                  {formatDate(item.purchasedAt)}
                  {#if item.warrantyMonths}
                    <span class="text-xs text-zinc-400">({item.warrantyMonths} mo)</span>
                  {/if}
                </dd>
              </div>
            {/if}
            {#if item.purchasePriceCents !== undefined && item.purchasePriceCents !== null}
              <div>
                <dt class="text-xs text-zinc-500 dark:text-zinc-400">Purchase Price</dt>
                <dd class="mt-0.5 font-medium">{formatPrice(item.purchasePriceCents, item.currency)}</dd>
              </div>
            {/if}
          {/if}
        </dl>

        <!-- Tags -->
        {#if (item.tags?.length ?? 0) > 0}
          <div>
            <h2 class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Tags</h2>
            <div class="mt-1.5 flex flex-wrap gap-1.5">
              {#each item.tags as tag (tag.id)}
                <span class="rounded-md bg-zinc-100 px-2 py-0.5 text-xs font-medium text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                  #{tag.name}
                </span>
              {/each}
            </div>
          </div>
        {/if}

        <!-- Notes -->
        {#if item.notes}
          <div>
            <h2 class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Notes</h2>
            <p class="mt-1.5 whitespace-pre-wrap rounded-lg border border-zinc-200 bg-white p-3 text-sm leading-relaxed text-zinc-700 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-300">
              {item.notes}
            </p>
          </div>
        {/if}

        <!-- Renewal Lineage -->
        {#if item.renewedFrom || item.renewedBy}
          <div class="space-y-2">
            <h2 class="flex items-center gap-1.5 text-xs font-medium text-zinc-500 dark:text-zinc-400">
              <History class="h-3.5 w-3.5" />
              <span>Renewal History</span>
            </h2>
            {#if item.renewedFrom}
              <button
                type="button"
                onclick={() => item?.renewedFrom && onSelectRelated(item.renewedFrom.id)}
                class="flex w-full items-center justify-between rounded-lg border border-zinc-200 px-3 py-2 text-left text-xs hover:bg-zinc-50 dark:border-zinc-800 dark:hover:bg-zinc-900"
              >
                <span>Renewed from: <strong>{item.renewedFrom.title}</strong></span>
                <span class="text-zinc-400">{formatDate(item.renewedFrom.expiresAt)} →</span>
              </button>
            {/if}
            {#if item.renewedBy}
              <button
                type="button"
                onclick={() => item?.renewedBy && onSelectRelated(item.renewedBy.id)}
                class="flex w-full items-center justify-between rounded-lg border border-zinc-200 px-3 py-2 text-left text-xs hover:bg-zinc-50 dark:border-zinc-800 dark:hover:bg-zinc-900"
              >
                <span>Replaced by renewal: <strong>{item.renewedBy.title}</strong></span>
                <span class="text-zinc-400">{formatDate(item.renewedBy.expiresAt)} →</span>
              </button>
            {/if}
          </div>
        {/if}

        <!-- Attachments -->
        <div>
          <div class="flex items-center justify-between">
            <h2 class="flex items-center gap-1.5 text-xs font-medium text-zinc-500 dark:text-zinc-400">
              <Paperclip class="h-3.5 w-3.5" />
              <span>Attachments ({item.attachments?.length ?? 0})</span>
            </h2>
            <label
              class="inline-flex cursor-pointer items-center gap-1 rounded-md border border-zinc-200 px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:text-zinc-200 dark:hover:bg-zinc-800"
            >
              <Upload class="h-3 w-3" />
              <span>{uploading ? 'Uploading...' : 'Add file'}</span>
              <input
                type="file"
                multiple
                class="sr-only"
                onchange={(e) => handleQuickUpload((e.currentTarget as HTMLInputElement).files)}
              />
            </label>
          </div>

          {#if (item.attachments?.length ?? 0) === 0}
            <p class="mt-2 rounded-lg border border-dashed border-zinc-200 p-4 text-center text-xs text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
              No attachments uploaded yet.
            </p>
          {:else}
            <ul class="mt-2.5 space-y-2">
              {#each item.attachments ?? [] as att (att.id)}
                <li class="rounded-lg border border-zinc-200 bg-white p-3 dark:border-zinc-800 dark:bg-zinc-900">
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <p class="truncate text-sm font-medium">{att.fileName}</p>
                      <div class="mt-1 flex flex-wrap items-center gap-2 text-xs text-zinc-500 dark:text-zinc-400">
                        <span>{formatBytes(att.sizeBytes)}</span>
                        <span>·</span>
                        <span class="inline-flex items-center gap-1">
                          {#if att.storageBackend === 'gdrive'}
                            <Cloud class="h-3 w-3 text-emerald-600 dark:text-emerald-400" />
                            <span>Google Drive</span>
                          {:else}
                            <HardDrive class="h-3 w-3" />
                            <span>Local</span>
                          {/if}
                        </span>
                      </div>
                    </div>
                  </div>
                  <div class="mt-2.5 flex flex-wrap items-center gap-2 border-t border-zinc-100 pt-2.5 dark:border-zinc-800">
                    <button
                      type="button"
                      onclick={() => onPreview(att)}
                      class="inline-flex items-center gap-1 rounded-md bg-zinc-100 px-2.5 py-1 text-xs font-medium text-zinc-800 hover:bg-zinc-200 dark:bg-zinc-800 dark:text-zinc-200 dark:hover:bg-zinc-700"
                    >
                      <Eye class="h-3 w-3" />
                      <span>Preview</span>
                    </button>
                    <a
                      href={api.attachmentUrl(att.id, true)}
                      class="inline-flex items-center gap-1 rounded-md border border-zinc-200 px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:text-zinc-300 dark:hover:bg-zinc-800"
                    >
                      <Download class="h-3 w-3" />
                      <span>Download</span>
                    </a>
                    {#if att.driveWebViewLink}
                      <a
                        href={att.driveWebViewLink}
                        target="_blank"
                        rel="noopener noreferrer"
                        class="inline-flex items-center gap-1 rounded-md border border-zinc-200 px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:text-zinc-300 dark:hover:bg-zinc-800"
                      >
                        <ExternalLink class="h-3 w-3" />
                        <span>Open in Drive</span>
                      </a>
                    {/if}
                    <button
                      type="button"
                      onclick={() => onRequestDeleteAttachment(att)}
                      class="ml-auto inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/60"
                    >
                      <Trash2 class="h-3 w-3" />
                      <span>Delete</span>
                    </button>
                  </div>
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      </div>
    </div>
  {/if}
</dialog>
