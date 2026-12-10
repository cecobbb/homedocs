<script lang="ts">
  import { untrack } from 'svelte';
  import { FileText, Paperclip, ShieldCheck, Upload, X } from '@lucide/svelte';
  import { api, ApiError } from '../api';
  import { addMonthsCalendar, formatBytes, todayISO } from '../dates';
  import { app } from '../stores.svelte';
  import type { Attachment, Item, ItemPayload, ItemType } from '../types';

  interface Props {
    open: boolean;
    mode: 'create' | 'edit' | 'renew';
    initialType?: ItemType;
    item?: Item | null;
    onClose: () => void;
    onSaved: (saved: Item) => void;
  }

  let { open, mode, initialType = 'document', item = null, onClose, onSaved }: Props = $props();

  let dialogEl: HTMLDialogElement | undefined = $state();
  let pressedOutside = false;

  // Form fields
  let type = $state<ItemType>('document');
  let title = $state('');
  let categoryId = $state('');
  let expiresAt = $state('');
  let warningDaysInput = $state('');
  let notes = $state('');

  // Document fields
  let issuer = $state('');
  let docNumber = $state('');
  let issuedAt = $state('');
  let renewalUrl = $state('');

  // Warranty fields
  let brand = $state('');
  let serialNumber = $state('');
  let vendor = $state('');
  let purchasedAt = $state('');
  let warrantyMonths = $state<string | number | null>('');
  let priceInput = $state<string | number | null>('');
  let currency = $state('USD');

  // Tags & attachments
  let selectedTags = $state<string[]>([]);
  let tagDraft = $state('');
  let queuedFiles = $state<File[]>([]);
  let existingAttachments = $state<Attachment[]>([]);
  let uploading = $state(false);
  let saving = $state(false);
  let errorMsg = $state('');
  let dragOver = $state(false);

  const filteredCategories = $derived(
    app.categories.filter((c) => c.itemType === type || c.itemType === 'both'),
  );

  const suggestedTags = $derived(
    app.tags.filter((t) => !selectedTags.includes(t.name.toLowerCase())).slice(0, 8),
  );

  $effect(() => {
    const el = dialogEl;
    if (!el) return;
    if (open && !el.open) {
      untrack(() => resetFromProps());
      el.showModal();
    } else if (!open && el.open) {
      el.close();
    }
  });

  function resetFromProps() {
    errorMsg = '';
    queuedFiles = [];
    tagDraft = '';

    if (mode === 'create' || !item) {
      type = initialType;
      title = '';
      categoryId = '';
      expiresAt = '';
      warningDaysInput = '';
      notes = '';
      issuer = '';
      docNumber = '';
      issuedAt = '';
      renewalUrl = '';
      brand = '';
      serialNumber = '';
      vendor = '';
      purchasedAt = initialType === 'warranty' ? todayISO() : '';
      warrantyMonths = '';
      priceInput = '';
      currency = app.settings.defaultCurrency || 'USD';
      selectedTags = [];
      existingAttachments = [];
      return;
    }

    type = item.type;
    title = item.title;
    categoryId = item.categoryId ?? '';
    warningDaysInput = item.warningDays?.length ? item.warningDays.join(', ') : '';
    notes = item.notes ?? '';
    issuer = item.issuer ?? '';
    docNumber = mode === 'renew' ? '' : (item.docNumber ?? '');
    renewalUrl = item.renewalUrl ?? '';
    brand = item.brand ?? '';
    serialNumber = item.serialNumber ?? '';
    vendor = item.vendor ?? '';
    currency = item.currency || app.settings.defaultCurrency || 'USD';
    selectedTags = (item.tags ?? []).map((t) => t.name.toLowerCase());

    if (mode === 'renew') {
      issuedAt = todayISO();
      purchasedAt = item.type === 'warranty' ? todayISO() : '';
      warrantyMonths = item.warrantyMonths ? String(item.warrantyMonths) : '';
      expiresAt =
        item.type === 'warranty' && item.warrantyMonths
          ? addMonthsCalendar(todayISO(), item.warrantyMonths)
          : '';
      priceInput = '';
      existingAttachments = [];
    } else {
      issuedAt = item.issuedAt ?? '';
      purchasedAt = item.purchasedAt ?? '';
      warrantyMonths = item.warrantyMonths ? String(item.warrantyMonths) : '';
      expiresAt = item.expiresAt ?? '';
      priceInput =
        item.purchasePriceCents !== undefined && item.purchasePriceCents !== null
          ? (item.purchasePriceCents / 100).toFixed(2)
          : '';
      existingAttachments = [...(item.attachments ?? [])];
    }
  }

  function applyWarrantyDuration(months: number) {
    if (!purchasedAt) {
      purchasedAt = todayISO();
    }
    warrantyMonths = String(months);
    const computed = addMonthsCalendar(purchasedAt, months);
    if (computed) {
      expiresAt = computed;
    }
  }

  function handlePurchaseOrMonthsChange() {
    const m = parseInt(String(warrantyMonths ?? ''), 10);
    if (purchasedAt && !Number.isNaN(m) && m > 0) {
      const computed = addMonthsCalendar(purchasedAt, m);
      if (computed) expiresAt = computed;
    }
  }

  function addTag(raw: string) {
    const clean = raw.trim().toLowerCase();
    if (!clean) return;
    if (!selectedTags.includes(clean)) {
      selectedTags = [...selectedTags, clean];
    }
    tagDraft = '';
  }

  function removeTag(tag: string) {
    selectedTags = selectedTags.filter((t) => t !== tag);
  }

  function handleTagKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault();
      addTag(tagDraft);
    }
  }

  async function handleFilesChosen(fileList: FileList | null) {
    if (!fileList || fileList.length === 0) return;
    const files = Array.from(fileList);

    if (mode === 'edit' && item) {
      uploading = true;
      errorMsg = '';
      try {
        for (const f of files) {
          const uploaded = await api.uploadAttachment(item.id, f);
          existingAttachments = [...existingAttachments, uploaded];
        }
        app.notify(`Uploaded ${files.length} file${files.length > 1 ? 's' : ''}`, 'success');
        app.bumpRevision();
      } catch (err) {
        errorMsg = err instanceof ApiError ? err.message : 'Failed to upload attachment';
      } finally {
        uploading = false;
      }
    } else {
      queuedFiles = [...queuedFiles, ...files];
    }
  }

  function removeQueuedFile(idx: number) {
    queuedFiles = queuedFiles.filter((_, i) => i !== idx);
  }

  function parseWarningDays(): number[] | undefined {
    const raw = warningDaysInput.trim();
    if (!raw) return undefined;
    const parsed = raw
      .split(/[\s,]+/)
      .map((s) => parseInt(s, 10))
      .filter((n) => !Number.isNaN(n) && n > 0);
    return parsed.length > 0 ? parsed : undefined;
  }

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (saving) return;

    if (tagDraft.trim()) {
      addTag(tagDraft);
    }

    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      errorMsg = 'Title is required.';
      return;
    }

    let priceCents: number | null = null;
    const priceStr = String(priceInput ?? '').trim();
    if (type === 'warranty' && priceStr !== '') {
      const parsedPrice = Number.parseFloat(priceStr);
      if (Number.isNaN(parsedPrice) || parsedPrice < 0) {
        errorMsg = 'Purchase price must be a valid positive number.';
        return;
      }
      priceCents = Math.round(parsedPrice * 100);
    }

    const monthsStr = String(warrantyMonths ?? '').trim();
    const monthsNum =
      type === 'warranty' && monthsStr !== '' ? Number.parseInt(monthsStr, 10) : null;

    const payload: ItemPayload = {
      type,
      title: trimmedTitle,
      categoryId: categoryId || null,
      expiresAt: expiresAt || null,
      warningDays: parseWarningDays(),
      notes: notes.trim(),
      issuer: type === 'document' ? issuer.trim() : '',
      docNumber: type === 'document' ? docNumber.trim() : '',
      issuedAt: type === 'document' ? issuedAt || null : null,
      renewalUrl: type === 'document' ? renewalUrl.trim() : '',
      brand: type === 'warranty' ? brand.trim() : '',
      serialNumber: type === 'warranty' ? serialNumber.trim() : '',
      vendor: type === 'warranty' ? vendor.trim() : '',
      purchasedAt: type === 'warranty' ? purchasedAt || null : null,
      warrantyMonths: monthsNum !== null && !Number.isNaN(monthsNum) && monthsNum > 0 ? monthsNum : null,
      purchasePriceCents: priceCents,
      currency: type === 'warranty' ? currency.trim().toUpperCase() || 'USD' : 'USD',
      tags: selectedTags,
    };

    saving = true;
    errorMsg = '';
    try {
      let saved: Item;
      if (mode === 'edit' && item) {
        saved = await api.updateItem(item.id, payload);
      } else if (mode === 'renew' && item) {
        saved = await api.renewItem(item.id, payload);
      } else {
        saved = await api.createItem(payload);
      }

      if (queuedFiles.length > 0) {
        const failed: string[] = [];
        for (const f of queuedFiles) {
          try {
            await api.uploadAttachment(saved.id, f);
          } catch (upErr) {
            failed.push(`${f.name}: ${upErr instanceof Error ? upErr.message : 'upload failed'}`);
          }
        }
        saved = await api.getItem(saved.id);
        if (failed.length > 0) {
          app.notify(`Item saved, but attachment upload failed: ${failed[0]}`, 'error');
        }
      }

      await app.loadReferenceData();
      app.bumpRevision();
      app.notify(
        mode === 'renew' ? 'Item renewed and previous version archived' : mode === 'edit' ? 'Item updated' : 'Item created',
        'success',
      );
      onSaved(saved);
    } catch (err) {
      errorMsg = err instanceof ApiError ? err.message : 'Failed to save item';
    } finally {
      saving = false;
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
    if (pressedOutside && isOutside(e, dialogEl) && !saving) {
      dialogEl.close();
    }
    pressedOutside = false;
  }

  function handleClose() {
    if (dialogEl) dialogEl.returnValue = '';
    if (open) onClose();
  }

  const heading = $derived(
    mode === 'renew' ? 'Renew Item' : mode === 'edit' ? 'Edit Item' : 'Add New Item',
  );
</script>

<!-- svelte-ignore a11y_autofocus -->
<dialog
  bind:this={dialogEl}
  aria-labelledby="item-form-title"
  closedby={saving ? 'none' : 'any'}
  onclose={handleClose}
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  class="my-0 mr-0 ml-auto h-dvh max-h-dvh w-full max-w-xl border-l border-zinc-200 bg-white p-0 text-zinc-900 shadow-2xl dark:border-zinc-800 dark:bg-zinc-950 dark:text-zinc-100"
>
  <form onsubmit={handleSubmit} class="flex h-full flex-col">
    <header class="flex items-center justify-between border-b border-zinc-200 px-5 py-4 dark:border-zinc-800">
      <div>
        <h1 id="item-form-title" class="text-base font-semibold tracking-tight">{heading}</h1>
        {#if mode === 'renew' && item}
          <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
            Archiving "{item.title}" and creating its renewed record.
          </p>
        {/if}
      </div>
      <button
        type="button"
        onclick={() => dialogEl?.close()}
        aria-label="Close form"
        class="rounded-lg p-1.5 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
      >
        <X class="h-4 w-4" />
      </button>
    </header>

    <div class="flex-1 space-y-5 overflow-y-auto px-5 py-5">
      {#if errorMsg}
        <div
          role="alert"
          class="rounded-lg border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
        >
          {errorMsg}
        </div>
      {/if}

      <!-- Segmented Type Switcher -->
      <div>
        <span class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Item Type</span>
        <div class="mt-1.5 grid grid-cols-2 gap-2 rounded-lg border border-zinc-200 bg-zinc-50 p-1 dark:border-zinc-800 dark:bg-zinc-900">
          <button
            type="button"
            disabled={mode === 'renew'}
            onclick={() => (type = 'document')}
            class="flex items-center justify-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors {type ===
            'document'
              ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-zinc-100'
              : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-200'}"
          >
            <FileText class="h-4 w-4" />
            <span>Document</span>
          </button>
          <button
            type="button"
            disabled={mode === 'renew'}
            onclick={() => {
              type = 'warranty';
              if (!purchasedAt && mode === 'create') purchasedAt = todayISO();
            }}
            class="flex items-center justify-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors {type ===
            'warranty'
              ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-zinc-100'
              : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-200'}"
          >
            <ShieldCheck class="h-4 w-4" />
            <span>Warranty</span>
          </button>
        </div>
      </div>

      <!-- Title & Category -->
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="sm:col-span-2">
          <label for="item-title" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
            Title <span class="text-rose-500" aria-hidden="true">*</span>
          </label>
          <input
            id="item-title"
            name="title"
            type="text"
            required
            autofocus
            bind:value={title}
            placeholder={type === 'document' ? 'e.g. Passport, Car Insurance' : 'e.g. MacBook Pro 14", Bosch Washer'}
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-zinc-400 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
          />
        </div>

        <div>
          <label for="item-category" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Category</label>
          <select
            id="item-category"
            name="categoryId"
            bind:value={categoryId}
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
          >
            <option value="">Uncategorized</option>
            {#each filteredCategories as cat (cat.id)}
              <option value={cat.id}>{cat.name}</option>
            {/each}
          </select>
        </div>

        <div>
          <label for="item-expires" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
            Expiration Date
          </label>
          <input
            id="item-expires"
            name="expiresAt"
            type="date"
            bind:value={expiresAt}
            class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
          />
          <p class="mt-1 text-[11px] text-zinc-500 dark:text-zinc-400">Leave blank for Lifetime / No Expiry</p>
        </div>
      </div>

      <!-- Type-specific section -->
      {#if type === 'document'}
        <div class="grid gap-4 rounded-xl border border-zinc-200 bg-zinc-50/70 p-4 dark:border-zinc-800 dark:bg-zinc-900/40 sm:grid-cols-2">
          <div>
            <label for="doc-issuer" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
              Issuer / Provider
            </label>
            <input
              id="doc-issuer"
              name="issuer"
              type="text"
              bind:value={issuer}
              placeholder="e.g. Ministry of Interior"
              class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
            />
          </div>
          <div>
            <label for="doc-number" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
              Document / Policy #
            </label>
            <input
              id="doc-number"
              name="docNumber"
              type="text"
              bind:value={docNumber}
              placeholder="Optional reference number"
              class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm font-mono-code dark:border-zinc-700 dark:bg-zinc-900"
            />
          </div>
          <div>
            <label for="doc-issued" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
              Issue Date
            </label>
            <input
              id="doc-issued"
              name="issuedAt"
              type="date"
              bind:value={issuedAt}
              class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
            />
          </div>
          <div>
            <label for="doc-renewal-url" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
              Renewal URL
            </label>
            <input
              id="doc-renewal-url"
              name="renewalUrl"
              type="url"
              bind:value={renewalUrl}
              placeholder="https://..."
              class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
            />
          </div>
        </div>
      {:else}
        <div class="space-y-4 rounded-xl border border-zinc-200 bg-zinc-50/70 p-4 dark:border-zinc-800 dark:bg-zinc-900/40">
          <!-- Warranty Duration Calculator -->
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label for="war-purchased" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Purchase Date
              </label>
              <input
                id="war-purchased"
                name="purchasedAt"
                type="date"
                bind:value={purchasedAt}
                onchange={handlePurchaseOrMonthsChange}
                class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
              />
            </div>

            <div>
              <label for="war-months" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Warranty Duration (months)
              </label>
              <input
                id="war-months"
                name="warrantyMonths"
                type="number"
                min="0"
                max="600"
                bind:value={warrantyMonths}
                oninput={handlePurchaseOrMonthsChange}
                placeholder="e.g. 24"
                class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
              />
            </div>

            <div class="sm:col-span-2">
              <span class="block text-[11px] font-medium text-zinc-500 dark:text-zinc-400">
                Warranty Calculator — auto-fills Expiration Date
              </span>
              <div class="mt-1.5 flex flex-wrap gap-1.5">
                {#each [
                  { label: '6 mo', m: 6 },
                  { label: '1 yr', m: 12 },
                  { label: '2 yr', m: 24 },
                  { label: '3 yr', m: 36 },
                  { label: '5 yr', m: 60 },
                ] as preset (preset.m)}
                  <button
                    type="button"
                    onclick={() => applyWarrantyDuration(preset.m)}
                    class="rounded-md border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 transition-colors hover:bg-zinc-100 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-200 dark:hover:bg-zinc-700 {Number(
                      warrantyMonths,
                    ) === preset.m
                      ? 'ring-2 ring-zinc-900 dark:ring-zinc-100'
                      : ''}"
                  >
                    +{preset.label}
                  </button>
                {/each}
              </div>
            </div>
          </div>

          <div class="grid gap-4 sm:grid-cols-2">
            <div>
              <label for="war-brand" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Brand / Model
              </label>
              <input
                id="war-brand"
                name="brand"
                type="text"
                bind:value={brand}
                placeholder="e.g. Apple / M4 Pro"
                class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
              />
            </div>
            <div>
              <label for="war-serial" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Serial Number
              </label>
              <input
                id="war-serial"
                name="serialNumber"
                type="text"
                bind:value={serialNumber}
                placeholder="Serial / IMEI"
                class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm font-mono-code dark:border-zinc-700 dark:bg-zinc-900"
              />
            </div>
            <div>
              <label for="war-vendor" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Store / Vendor
              </label>
              <input
                id="war-vendor"
                name="vendor"
                type="text"
                bind:value={vendor}
                placeholder="e.g. Amazon, Best Buy"
                class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
              />
            </div>
            <div class="grid grid-cols-3 gap-2">
              <div class="col-span-2">
                <label for="war-price" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                  Price
                </label>
                <input
                  id="war-price"
                  name="price"
                  type="number"
                  min="0"
                  step="0.01"
                  bind:value={priceInput}
                  placeholder="0.00"
                  class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
                />
              </div>
              <div>
                <label for="war-currency" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                  Curr.
                </label>
                <input
                  id="war-currency"
                  name="currency"
                  type="text"
                  maxlength="5"
                  bind:value={currency}
                  class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-2.5 py-2 text-sm uppercase dark:border-zinc-700 dark:bg-zinc-900"
                />
              </div>
            </div>
          </div>
        </div>
      {/if}

      <!-- Custom Warning Lead Days Override -->
      <div>
        <label for="item-warning-days" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
          Warning Lead Days Override (optional)
        </label>
        <input
          id="item-warning-days"
          name="warningDays"
          type="text"
          bind:value={warningDaysInput}
          aria-describedby="warning-days-help"
          placeholder={`Default: ${app.settings.defaultWarningDays.join(', ')}`}
          class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
        />
        <p id="warning-days-help" class="mt-1 text-[11px] text-zinc-500 dark:text-zinc-400">
          Comma-separated days before expiry (e.g. <code class="font-mono-code">90, 30, 7</code> for passports). Blank uses global defaults ({app.settings.defaultWarningDays.join(', ')}d).
        </p>
      </div>

      <!-- Tags -->
      <div>
        <label for="item-tags-input" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Tags</label>
        <div class="mt-1.5 flex flex-wrap items-center gap-1.5 rounded-lg border border-zinc-200 bg-white px-2.5 py-2 dark:border-zinc-700 dark:bg-zinc-900">
          {#each selectedTags as t (t)}
            <span class="inline-flex items-center gap-1 rounded-md bg-zinc-100 px-2 py-0.5 text-xs font-medium text-zinc-800 dark:bg-zinc-800 dark:text-zinc-200">
              #{t}
              <button
                type="button"
                onclick={() => removeTag(t)}
                aria-label={`Remove tag ${t}`}
                class="text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-100"
              >
                ×
              </button>
            </span>
          {/each}
          <input
            id="item-tags-input"
            type="text"
            bind:value={tagDraft}
            onkeydown={handleTagKeydown}
            placeholder="Type tag & press Enter..."
            class="min-w-32 flex-1 bg-transparent text-sm outline-none placeholder:text-zinc-400"
          />
        </div>
        {#if suggestedTags.length > 0}
          <div class="mt-1.5 flex flex-wrap gap-1">
            {#each suggestedTags as st (st.id)}
              <button
                type="button"
                onclick={() => addTag(st.name)}
                class="rounded border border-zinc-200 px-1.5 py-0.5 text-[11px] text-zinc-600 hover:bg-zinc-100 dark:border-zinc-800 dark:text-zinc-400 dark:hover:bg-zinc-800"
              >
                + #{st.name}
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Notes -->
      <div>
        <label for="item-notes" class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">Notes</label>
        <textarea
          id="item-notes"
          name="notes"
          rows="3"
          bind:value={notes}
          placeholder="Coverage details, claim instructions, storage location..."
          class="mt-1.5 block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-900"
        ></textarea>
      </div>

      <!-- Attachments Dropzone -->
      <div>
        <span class="block text-xs font-medium text-zinc-700 dark:text-zinc-300">
          Attachments (PDFs, Receipts, Scans)
        </span>
        <label
          for="item-file-input"
          ondragover={(e) => {
            e.preventDefault();
            dragOver = true;
          }}
          ondragleave={() => (dragOver = false)}
          ondrop={(e) => {
            e.preventDefault();
            dragOver = false;
            handleFilesChosen(e.dataTransfer?.files ?? null);
          }}
          class="mt-1.5 flex cursor-pointer flex-col items-center justify-center rounded-xl border border-dashed px-4 py-5 text-center transition-colors {dragOver
            ? 'border-zinc-900 bg-zinc-100 dark:border-zinc-200 dark:bg-zinc-800'
            : 'border-zinc-300 bg-zinc-50/70 hover:border-zinc-400 dark:border-zinc-700 dark:bg-zinc-900/40 dark:hover:border-zinc-600'}"
        >
          <Upload class="h-5 w-5 text-zinc-400" />
          <p class="mt-1.5 text-xs font-medium text-zinc-700 dark:text-zinc-300">
            {uploading ? 'Uploading...' : 'Drop files here or click to browse'}
          </p>
          <p class="mt-0.5 text-[11px] text-zinc-500 dark:text-zinc-400">
            PDF, PNG, JPG, WebP, DOCX, XLSX (saved to Google Drive if connected)
          </p>
          <input
            id="item-file-input"
            type="file"
            multiple
            class="sr-only"
            onchange={(e) => handleFilesChosen((e.currentTarget as HTMLInputElement).files)}
          />
        </label>

        {#if existingAttachments.length > 0 || queuedFiles.length > 0}
          <ul class="mt-2.5 space-y-1.5">
            {#each existingAttachments as att (att.id)}
              <li class="flex items-center justify-between rounded-lg border border-zinc-200 px-3 py-2 text-xs dark:border-zinc-800">
                <div class="flex min-w-0 items-center gap-2">
                  <Paperclip class="h-3.5 w-3.5 shrink-0 text-zinc-400" />
                  <span class="truncate font-medium">{att.fileName}</span>
                  <span class="text-zinc-400">({formatBytes(att.sizeBytes)})</span>
                </div>
                <span class="rounded bg-zinc-100 px-1.5 py-0.5 text-[10px] font-medium text-zinc-600 dark:bg-zinc-800 dark:text-zinc-400">
                  {att.storageBackend === 'gdrive' ? 'Google Drive' : 'Local'}
                </span>
              </li>
            {/each}
            {#each queuedFiles as qf, i (qf.name + i)}
              <li class="flex items-center justify-between rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2 text-xs dark:border-zinc-800 dark:bg-zinc-900">
                <div class="flex min-w-0 items-center gap-2">
                  <Paperclip class="h-3.5 w-3.5 shrink-0 text-zinc-400" />
                  <span class="truncate font-medium">{qf.name}</span>
                  <span class="text-zinc-400">({formatBytes(qf.size)})</span>
                </div>
                <button
                  type="button"
                  onclick={() => removeQueuedFile(i)}
                  class="text-zinc-400 hover:text-rose-600"
                  aria-label={`Remove ${qf.name}`}
                >
                  Remove
                </button>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    </div>

    <footer class="flex items-center justify-end gap-2.5 border-t border-zinc-200 px-5 py-3.5 dark:border-zinc-800">
      <button
        type="button"
        disabled={saving}
        onclick={() => dialogEl?.close()}
        class="rounded-lg border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-700 hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
      >
        Cancel
      </button>
      <button
        type="submit"
        disabled={saving || uploading}
        class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-200"
      >
        {saving
          ? 'Saving...'
          : mode === 'renew'
            ? 'Save Renewal'
            : mode === 'edit'
              ? 'Save Changes'
              : 'Create Item'}
      </button>
    </footer>
  </form>
</dialog>
