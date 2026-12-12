<script lang="ts">
  import { untrack } from 'svelte';
  import {
    Camera,
    ChevronDown,
    FileText,
    Paperclip,
    ScanText,
    ShieldCheck,
    Sparkles,
    Upload,
    X,
  } from '@lucide/svelte';
  import { api, ApiError } from '../api';
  import { suggestCategoryId } from '../categoryMatch';
  import { addMonthsCalendar, formatBytes, todayISO } from '../dates';
  import { OCR_LANGUAGES, scanImageFile } from '../ocr';
  import type { ParsedScanResult } from '../ocrParser';
  import { app } from '../stores.svelte';
  import type { Attachment, Item, ItemPayload, ItemType } from '../types';
  import CameraCaptureModal from './CameraCaptureModal.svelte';
  import CategoryIcon from './CategoryIcon.svelte';
  import DateInput from './DateInput.svelte';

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

  // Disclosure sections
  let detailsOpen = $state(false);
  let optionsOpen = $state(false);

  // Camera, AI Scan & Offline OCR state
  let cameraModalOpen = $state(false);
  let nativeCameraInputEl: HTMLInputElement | undefined = $state();
  let scanFileInputEl: HTMLInputElement | undefined = $state();
  let scanEngine = $state<'ai' | 'local'>('local');
  let scanEngineSaved = false;
  let ocrLang = $state('eng+bul');
  let scanning = $state(false);
  let scanStatus = $state('');
  let scanProgress = $state(0);
  let scanAbort: AbortController | null = null;
  let scanSummary = $state<{
    filledFields: string[];
    confidence?: number;
    engineLabel: string;
    rawText: string;
  } | null>(null);
  let scanError = $state('');

  if (typeof window !== 'undefined') {
    try {
      const savedLang = localStorage.getItem('homedocs_ocr_lang');
      if (savedLang && OCR_LANGUAGES.some((l) => l.code === savedLang)) {
        ocrLang = savedLang;
      }
      const savedEngine = localStorage.getItem('homedocs_scan_engine');
      if (savedEngine === 'ai' || savedEngine === 'local') {
        scanEngine = savedEngine;
        scanEngineSaved = true;
      }
    } catch {
      // ignore storage failure
    }
  }

  $effect(() => {
    if (!app.aiScanConfigured) {
      scanEngine = 'local';
    } else if (!scanEngineSaved) {
      scanEngine = 'ai';
    }
  });

  function setScanEngine(next: 'ai' | 'local') {
    scanEngine = next;
    scanEngineSaved = true;
    if (typeof window !== 'undefined') {
      try {
        localStorage.setItem('homedocs_scan_engine', next);
      } catch {
        // ignore storage failure
      }
    }
  }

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
  let formResetSeq = $state(0);
  let categoryTouchedByUser = $state(false);

  const filteredCategories = $derived(
    app.categories.filter((c) => c.itemType === type || c.itemType === 'both'),
  );

  const selectedCategory = $derived(app.categories.find((c) => c.id === categoryId) ?? null);

  $effect(() => {
    if (categoryId && app.categories.length > 0 && !filteredCategories.some((c) => c.id === categoryId)) {
      categoryId = '';
    }
  });

  $effect(() => {
    if (mode !== 'create' || categoryTouchedByUser) return;
    const suggested = suggestCategoryId(title, app.categories, type);
    if (suggested) {
      categoryId = suggested;
    }
  });

  const suggestedTags = $derived(
    app.tags.filter((t) => !selectedTags.includes(t.name.toLowerCase())).slice(0, 8),
  );

  const detailsFilledCount = $derived.by(() => {
    if (type === 'document') {
      return [issuer.trim(), docNumber.trim(), issuedAt.trim(), renewalUrl.trim()].filter(Boolean)
        .length;
    }
    return [
      purchasedAt.trim(),
      String(warrantyMonths ?? '').trim(),
      brand.trim(),
      serialNumber.trim(),
      vendor.trim(),
      String(priceInput ?? '').trim(),
    ].filter(Boolean).length;
  });

  const optionsFilledCount = $derived.by(() => {
    return [warningDaysInput.trim(), selectedTags.length > 0 ? 'tags' : '', notes.trim()].filter(
      Boolean,
    ).length;
  });

  $effect(() => {
    const el = dialogEl;
    if (!el) return;
    if (open && !el.open) {
      untrack(() => resetFromProps());
      el.showModal();
    } else if (!open && el.open) {
      untrack(() => cancelScan());
      cameraModalOpen = false;
      el.close();
    }
  });

  function setOcrLang(lang: string) {
    ocrLang = lang;
    try {
      localStorage.setItem('homedocs_ocr_lang', lang);
    } catch {
      // ignore storage failure
    }
  }

  function cancelScan() {
    if (scanAbort) {
      scanAbort.abort();
      scanAbort = null;
    }
    scanning = false;
    scanStatus = '';
    scanProgress = 0;
  }

  function triggerTakePhoto() {
    if (typeof window === 'undefined') return;
    const isCoarse = window.matchMedia('(pointer: coarse)').matches;
    const hasWebcam = Boolean(navigator.mediaDevices?.getUserMedia);
    if (isCoarse || !hasWebcam) {
      nativeCameraInputEl?.click();
    } else {
      cameraModalOpen = true;
    }
  }

  function applyParsedFields(
    parsed: Omit<ParsedScanResult, 'filledFields'> & { categoryName?: string },
  ): string[] {
    const applied: string[] = [];
    const overwriteEmptyOnly = mode === 'edit';

    if (mode === 'create' && parsed.suggestedType && !title.trim()) {
      type = parsed.suggestedType;
    }

    if (parsed.title && (!overwriteEmptyOnly || !title.trim())) {
      title = parsed.title;
      applied.push('Title');
    }
    if (parsed.expiresAt && (!overwriteEmptyOnly || !expiresAt)) {
      expiresAt = parsed.expiresAt;
      applied.push('Expiration Date');
    }
    if (parsed.issuer && (!overwriteEmptyOnly || !issuer.trim())) {
      issuer = parsed.issuer;
      applied.push('Issuer');
    }
    if (parsed.docNumber && (!overwriteEmptyOnly || !docNumber.trim())) {
      docNumber = parsed.docNumber;
      applied.push('Document #');
    }
    if (parsed.issuedAt && (!overwriteEmptyOnly || !issuedAt)) {
      issuedAt = parsed.issuedAt;
      applied.push('Issue Date');
    }
    if (parsed.renewalUrl && (!overwriteEmptyOnly || !renewalUrl.trim())) {
      renewalUrl = parsed.renewalUrl;
      applied.push('Renewal URL');
    }
    if (parsed.purchasedAt && (!overwriteEmptyOnly || !purchasedAt)) {
      purchasedAt = parsed.purchasedAt;
      applied.push('Purchase Date');
    }
    if (parsed.warrantyMonths && (!overwriteEmptyOnly || !String(warrantyMonths ?? '').trim())) {
      warrantyMonths = String(parsed.warrantyMonths);
      applied.push('Warranty Duration');
    }
    if (parsed.brand && (!overwriteEmptyOnly || !brand.trim())) {
      brand = parsed.brand;
      applied.push('Brand');
    }
    if (parsed.serialNumber && (!overwriteEmptyOnly || !serialNumber.trim())) {
      serialNumber = parsed.serialNumber;
      applied.push('Serial #');
    }
    if (parsed.vendor && (!overwriteEmptyOnly || !vendor.trim())) {
      vendor = parsed.vendor;
      applied.push('Store / Vendor');
    }
    if (parsed.price && (!overwriteEmptyOnly || !String(priceInput ?? '').trim())) {
      priceInput = parsed.price;
      applied.push('Price');
    }
    if (parsed.currency && (!overwriteEmptyOnly || !currency.trim() || currency === 'USD')) {
      currency = parsed.currency;
    }
    if (!categoryId || !categoryTouchedByUser) {
      let suggestedCat: string | null = null;
      if (parsed.categoryName) {
        const wanted = parsed.categoryName.trim().toLowerCase();
        const directCat = app.categories.find(
          (c) => (c.itemType === type || c.itemType === 'both') && c.name.trim().toLowerCase() === wanted,
        );
        if (directCat) {
          suggestedCat = directCat.id;
        }
      }
      if (!suggestedCat) {
        const scanSource = [
          parsed.title,
          parsed.categoryName,
          parsed.issuer,
          parsed.vendor,
          parsed.brand,
          parsed.rawText,
        ]
          .filter(Boolean)
          .join(' ');
        suggestedCat = suggestCategoryId(scanSource, app.categories, type);
      }
      if (suggestedCat) {
        categoryId = suggestedCat;
        applied.push('Category');
      }
    }

    const detailKeys = [
      'Issuer',
      'Document #',
      'Issue Date',
      'Renewal URL',
      'Purchase Date',
      'Warranty Duration',
      'Brand',
      'Serial #',
      'Store / Vendor',
      'Price',
    ];
    if (applied.some((f) => detailKeys.includes(f))) {
      detailsOpen = true;
    }

    return applied;
  }

  async function processScannedFile(file: File) {
    // Always attach the original file first so nothing is lost if scan fails or is cancelled
    await handleFilesChosen([file]);

    cancelScan();
    scanError = '';
    scanSummary = null;

    const useAI = scanEngine === 'ai' && app.aiScanConfigured;
    const isPDF = file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf');
    if (!useAI && isPDF) {
      scanError = 'Local OCR supports images only. Switch to AI Scan for PDFs.';
      return;
    }

    scanning = true;
    scanStatus = useAI ? 'Analyzing with Gemini AI...' : 'Preparing image...';
    scanProgress = useAI ? 0.45 : 0.05;

    const controller = new AbortController();
    scanAbort = controller;

    try {
      if (useAI) {
        const aiRes = await api.scanDocument(file, controller.signal);
        if (controller.signal.aborted) return;

        const applied = applyParsedFields(aiRes);
        scanSummary = {
          filledFields: applied,
          engineLabel: 'Gemini AI',
          rawText: aiRes.rawText ?? '',
        };
      } else {
        const { parsed, confidence } = await scanImageFile(
          file,
          ocrLang,
          (info) => {
            scanStatus = info.status;
            scanProgress = info.progress;
          },
          controller.signal,
        );

        if (controller.signal.aborted) return;

        const applied = applyParsedFields(parsed);
        scanSummary = {
          filledFields: applied,
          confidence,
          engineLabel: 'Local OCR',
          rawText: parsed.rawText,
        };
      }
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return;
      }
      scanError =
        err instanceof ApiError || err instanceof Error ? err.message : 'Could not scan file.';
    } finally {
      if (scanAbort === controller) {
        scanAbort = null;
        scanning = false;
      }
    }
  }

  function resetFromProps() {
    formResetSeq += 1;
    categoryTouchedByUser = false;
    cancelScan();
    cameraModalOpen = false;
    scanSummary = null;
    scanError = '';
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
      purchasedAt = '';
      warrantyMonths = '';
      priceInput = '';
      currency = app.settings.defaultCurrency || 'USD';
      selectedTags = [];
      existingAttachments = [];
      detailsOpen = false;
      optionsOpen = false;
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
      detailsOpen = false;
      optionsOpen = false;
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

      const hasDetails =
        item.type === 'document'
          ? Boolean(issuer.trim() || docNumber.trim() || issuedAt.trim() || renewalUrl.trim())
          : Boolean(
              purchasedAt.trim() ||
                String(warrantyMonths ?? '').trim() ||
                brand.trim() ||
                serialNumber.trim() ||
                vendor.trim() ||
                String(priceInput ?? '').trim(),
            );
      const hasOptions = Boolean(
        warningDaysInput.trim() || selectedTags.length > 0 || notes.trim(),
      );
      detailsOpen = hasDetails;
      optionsOpen = hasOptions;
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
    if (e.key === 'Enter') {
      e.preventDefault();
      if (e.isComposing || e.keyCode === 229) return;
      addTag(tagDraft);
    } else if (e.key === ',' && !e.isComposing && e.keyCode !== 229) {
      e.preventDefault();
      addTag(tagDraft);
    }
  }

  async function handleFilesChosen(fileList: FileList | File[] | null) {
    if (!fileList || fileList.length === 0) return;
    const files = Array.isArray(fileList) ? fileList : Array.from(fileList);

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
        detailsOpen = true;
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
    if (!dialogEl || cameraModalOpen || 'closedBy' in HTMLDialogElement.prototype) return;
    pressedOutside = isOutside(e, dialogEl);
  }

  function handlePointerUp(e: PointerEvent) {
    if (!dialogEl || cameraModalOpen || 'closedBy' in HTMLDialogElement.prototype) return;
    if (pressedOutside && isOutside(e, dialogEl) && !saving) {
      dialogEl.close();
    }
    pressedOutside = false;
  }

  function handleClose() {
    cancelScan();
    cameraModalOpen = false;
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
  oncancel={(e) => {
    if (saving) e.preventDefault();
  }}
  onclose={handleClose}
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  class="my-0 mr-0 ml-auto h-dvh max-h-dvh w-full max-w-xl border-l border-slate-200 bg-white p-0 text-slate-900 shadow-2xl dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100"
>
  <form method="POST" onsubmit={handleSubmit} class="flex h-full flex-col">
    <header class="flex items-center justify-between border-b border-slate-200 px-5 py-4 dark:border-slate-800">
      <div>
        <h1 id="item-form-title" class="text-base font-semibold tracking-tight">{heading}</h1>
        {#if mode === 'renew' && item}
          <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
            Archiving "{item.title}" and creating its renewed record.
          </p>
        {/if}
      </div>
      <button
        type="button"
        onclick={() => dialogEl?.close()}
        aria-label="Close form"
        class="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white"
      >
        <X class="h-4 w-4" />
      </button>
    </header>

    <div class="flex-1 space-y-4 overflow-y-auto px-5 py-5">
      {#if errorMsg}
        <div
          role="alert"
          class="rounded-lg border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
        >
          {errorMsg}
        </div>
      {/if}

      <!-- Quick Camera, AI Scan & Offline OCR Bar -->
      <div class="rounded-xl border border-blue-200/80 bg-blue-50/50 p-3 dark:border-blue-900/60 dark:bg-blue-950/25">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              disabled={scanning || saving}
              onclick={triggerTakePhoto}
              class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 disabled:opacity-50 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
            >
              <Camera class="h-3.5 w-3.5" />
              <span>Take Photo</span>
            </button>
            <button
              type="button"
              disabled={scanning || saving}
              onclick={() => scanFileInputEl?.click()}
              class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
            >
              {#if scanEngine === 'ai' && app.aiScanConfigured}
                <Sparkles class="h-3.5 w-3.5 text-blue-600 dark:text-blue-400" />
                <span>Scan File</span>
              {:else}
                <ScanText class="h-3.5 w-3.5 text-blue-600 dark:text-blue-400" />
                <span>Scan Image</span>
              {/if}
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            {#if app.aiScanConfigured}
              <div
                role="group"
                aria-label="Scan engine"
                class="inline-flex rounded-lg border border-slate-200 bg-white p-0.5 text-[11px] dark:border-slate-700 dark:bg-slate-900"
              >
                <button
                  type="button"
                  disabled={scanning}
                  aria-pressed={scanEngine === 'ai'}
                  onclick={() => setScanEngine('ai')}
                  class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 font-medium transition-colors disabled:opacity-50 {scanEngine ===
                  'ai'
                    ? 'bg-blue-600 text-white'
                    : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-white'}"
                >
                  <Sparkles class="h-3 w-3" />
                  <span>AI Scan</span>
                </button>
                <button
                  type="button"
                  disabled={scanning}
                  aria-pressed={scanEngine === 'local'}
                  onclick={() => setScanEngine('local')}
                  class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 font-medium transition-colors disabled:opacity-50 {scanEngine ===
                  'local'
                    ? 'bg-slate-800 text-white dark:bg-slate-700'
                    : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-white'}"
                >
                  <ScanText class="h-3 w-3" />
                  <span>Local OCR</span>
                </button>
              </div>
            {/if}

            {#if scanEngine === 'local'}
              <label for="ocr-lang-select" class="sr-only">OCR language</label>
              <select
                id="ocr-lang-select"
                aria-label="OCR language"
                disabled={scanning}
                value={ocrLang}
                onchange={(e) => setOcrLang((e.currentTarget as HTMLSelectElement).value)}
                class="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
              >
                {#each OCR_LANGUAGES as lang (lang.code)}
                  <option value={lang.code}>{lang.label}</option>
                {/each}
              </select>
            {/if}
          </div>
        </div>

        <input
          bind:this={nativeCameraInputEl}
          type="file"
          accept="image/*"
          capture="environment"
          class="sr-only"
          tabindex="-1"
          aria-hidden="true"
          onchange={(e) => {
            const input = e.currentTarget as HTMLInputElement;
            const file = input.files?.[0];
            input.value = '';
            if (file) void processScannedFile(file);
          }}
        />
        <input
          bind:this={scanFileInputEl}
          type="file"
          accept={scanEngine === 'ai' && app.aiScanConfigured ? 'image/*,application/pdf' : 'image/*'}
          class="sr-only"
          tabindex="-1"
          aria-hidden="true"
          onchange={(e) => {
            const input = e.currentTarget as HTMLInputElement;
            const file = input.files?.[0];
            input.value = '';
            if (file) void processScannedFile(file);
          }}
        />

        {#if scanning}
          <div class="mt-2.5 space-y-1.5 border-t border-blue-200/70 pt-2.5 dark:border-blue-900/50">
            <div class="flex items-center justify-between gap-2 text-xs">
              <span class="font-medium text-blue-900 dark:text-blue-200">{scanStatus}</span>
              <div class="flex items-center gap-2">
                <span class="font-mono-code text-[11px] text-blue-700 dark:text-blue-300">
                  {Math.round(scanProgress * 100)}%
                </span>
                <button
                  type="button"
                  onclick={cancelScan}
                  class="rounded px-1.5 py-0.5 text-[11px] font-medium text-rose-700 hover:bg-rose-100/70 dark:text-rose-300 dark:hover:bg-rose-950/60"
                >
                  Cancel
                </button>
              </div>
            </div>
            <progress
              value={Math.round(scanProgress * 100)}
              max="100"
              aria-label="OCR scan progress"
              class="h-1.5 w-full overflow-hidden rounded-full accent-blue-600"
            ></progress>
          </div>
        {:else if scanError}
          <div
            role="alert"
            class="mt-2.5 flex items-center justify-between gap-2 border-t border-blue-200/70 pt-2 text-xs text-rose-700 dark:border-blue-900/50 dark:text-rose-300"
          >
            <span>{scanError}</span>
            <button
              type="button"
              onclick={() => (scanError = '')}
              aria-label="Dismiss scan error"
              class="rounded p-0.5 hover:bg-rose-100/60 dark:hover:bg-rose-950/60"
            >
              <X class="h-3.5 w-3.5" />
            </button>
          </div>
        {:else if scanSummary}
          <div class="mt-2.5 border-t border-blue-200/70 pt-2.5 text-xs dark:border-blue-900/50">
            <div class="flex items-start justify-between gap-2">
              <div class="flex items-start gap-1.5 text-slate-700 dark:text-slate-200">
                <Sparkles class="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
                <div>
                  {#if scanSummary.filledFields.length > 0}
                    <span class="font-medium">
                      {scanSummary.confidence === undefined
                        ? `Auto-filled with ${scanSummary.engineLabel}:`
                        : 'Auto-filled:'}
                    </span>
                    <span> {scanSummary.filledFields.join(', ')}</span>
                    <span class="text-slate-500 dark:text-slate-400">
                      {#if scanSummary.confidence !== undefined}
                        ({scanSummary.confidence}% confidence — please review)
                      {:else}
                        (please review)
                      {/if}
                    </span>
                  {:else}
                    <span>
                      File attached, but {scanSummary.engineLabel} did not detect structured fields{scanSummary.confidence !==
                      undefined
                        ? ` (${scanSummary.confidence}% confidence)`
                        : ''}.
                    </span>
                  {/if}
                </div>
              </div>
              <button
                type="button"
                onclick={() => (scanSummary = null)}
                aria-label="Dismiss scan summary"
                class="rounded p-0.5 text-slate-500 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800"
              >
                <X class="h-3.5 w-3.5" />
              </button>
            </div>
            {#if scanSummary.rawText.trim()}
              <details class="mt-1.5">
                <summary class="cursor-pointer text-[11px] font-medium text-blue-700 hover:underline dark:text-blue-300">
                  View extracted text
                </summary>
                <pre class="mt-1.5 max-h-28 overflow-auto rounded-lg border border-slate-200 bg-white p-2 font-mono-code text-[11px] whitespace-pre-wrap text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300">{scanSummary.rawText.trim()}</pre>
              </details>
            {/if}
          </div>
        {:else}
          <p class="mt-1.5 text-[11px] text-slate-600 dark:text-slate-400">
            {#if scanEngine === 'ai' && app.aiScanConfigured}
              Snap or pick a photo/PDF to attach it and auto-fill fields with Gemini Vision AI.
            {:else}
              Snap or pick a photo to attach it and auto-fill dates &amp; fields locally in your browser.
            {/if}
          </p>
        {/if}
      </div>

      <!-- Segmented Type Switcher -->
      <div>
        <span id="item-type-label" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Item Type</span>
        <div
          role="group"
          aria-labelledby="item-type-label"
          class="mt-1.5 grid grid-cols-2 gap-2 rounded-lg border border-slate-200 bg-slate-50 p-1 dark:border-slate-800 dark:bg-slate-950"
        >
          <button
            type="button"
            disabled={mode === 'renew'}
            aria-pressed={type === 'document'}
            onclick={() => (type = 'document')}
            class="flex items-center justify-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors {type ===
            'document'
              ? 'bg-white text-blue-700 shadow-xs dark:bg-slate-800 dark:text-blue-300'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
          >
            <FileText class="h-4 w-4" />
            <span>Document</span>
          </button>
          <button
            type="button"
            disabled={mode === 'renew'}
            aria-pressed={type === 'warranty'}
            onclick={() => (type = 'warranty')}
            class="flex items-center justify-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors {type ===
            'warranty'
              ? 'bg-white text-blue-700 shadow-xs dark:bg-slate-800 dark:text-blue-300'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
          >
            <ShieldCheck class="h-4 w-4" />
            <span>Warranty</span>
          </button>
        </div>
      </div>

      <!-- Essentials: Title, Expiration Date, Category -->
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="sm:col-span-2">
          <label for="item-title" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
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
            class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-500 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
          />
        </div>

        <div>
          <label for="item-expires" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
            Expiration Date
          </label>
          <DateInput
            id="item-expires"
            name="expiresAt"
            bind:value={expiresAt}
            resetKey={formResetSeq}
            describedBy="item-expires-help"
            inputClass="bg-white dark:bg-slate-950"
          />
          <p id="item-expires-help" class="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
            Type DD.MM.YYYY or pick calendar · Blank = Lifetime
          </p>
        </div>

        <div>
          <label for="item-category" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Category</label>
          <div class="mt-1.5 flex items-center gap-2">
            <CategoryIcon category={selectedCategory} itemType={type} size="md" />
            <select
              id="item-category"
              name="categoryId"
              bind:value={categoryId}
              onchange={() => (categoryTouchedByUser = true)}
              class="block min-w-0 flex-1 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
            >
              <option value="">Uncategorized</option>
              {#each filteredCategories as cat (cat.id)}
                <option value={cat.id}>{cat.name}</option>
              {/each}
            </select>
          </div>
        </div>

        {#if type === 'warranty'}
          <div class="sm:col-span-2">
            <span class="block text-[11px] font-medium text-slate-500 dark:text-slate-400">
              Quick Warranty Term (from purchase date or today)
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
                  aria-pressed={Number(warrantyMonths) === preset.m}
                  onclick={() => applyWarrantyDuration(preset.m)}
                  class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700 {Number(
                    warrantyMonths,
                  ) === preset.m
                    ? 'ring-2 ring-blue-600 dark:ring-blue-400'
                    : ''}"
                >
                  +{preset.label}
                </button>
              {/each}
            </div>
          </div>
        {/if}
      </div>

      <!-- Attachments Dropzone (kept compact on first screen) -->
      <div>
        <span class="block text-xs font-medium text-slate-700 dark:text-slate-300">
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
          class="mt-1.5 flex cursor-pointer items-center justify-center gap-3 rounded-xl border border-dashed px-4 py-3.5 text-left transition-colors has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-blue-600 dark:has-[:focus-visible]:outline-blue-400 {dragOver
            ? 'border-blue-600 bg-blue-50/70 dark:border-blue-400 dark:bg-blue-950/30'
            : 'border-slate-300 bg-slate-50/70 hover:border-slate-400 dark:border-slate-700 dark:bg-slate-950/50 dark:hover:border-slate-600'}"
        >
          <Upload class="h-4 w-4 shrink-0 text-slate-400" />
          <div class="min-w-0">
            <p class="text-xs font-medium text-slate-700 dark:text-slate-300">
              {uploading ? 'Uploading...' : 'Drop files here or click to browse'}
            </p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              PDF, PNG, JPG, WebP, DOCX, XLSX
            </p>
          </div>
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
              <li class="flex items-center justify-between rounded-lg border border-slate-200 px-3 py-2 text-xs dark:border-slate-800">
                <div class="flex min-w-0 items-center gap-2">
                  <Paperclip class="h-3.5 w-3.5 shrink-0 text-slate-500 dark:text-slate-400" />
                  <span class="truncate font-medium">{att.fileName}</span>
                  <span class="text-slate-500 dark:text-slate-400">({formatBytes(att.sizeBytes)})</span>
                </div>
                <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-400">
                  {att.storageBackend === 'gdrive' ? 'Google Drive' : 'Local'}
                </span>
              </li>
            {/each}
            {#each queuedFiles as qf, i (qf.name + i)}
              <li class="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-xs dark:border-slate-800 dark:bg-slate-950/60">
                <div class="flex min-w-0 items-center gap-2">
                  <Paperclip class="h-3.5 w-3.5 shrink-0 text-slate-500 dark:text-slate-400" />
                  <span class="truncate font-medium">{qf.name}</span>
                  <span class="text-slate-500 dark:text-slate-400">({formatBytes(qf.size)})</span>
                </div>
                <button
                  type="button"
                  onclick={() => removeQueuedFile(i)}
                  class="text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
                  aria-label={`Remove ${qf.name}`}
                >
                  Remove
                </button>
              </li>
            {/each}
          </ul>
        {/if}
      </div>

      <!-- Dropdown 1: Type-specific details -->
      <details
        bind:open={detailsOpen}
        class="form-disclosure rounded-xl border border-slate-200 bg-slate-50/70 dark:border-slate-800 dark:bg-slate-950/50"
      >
        <summary class="flex cursor-pointer items-center justify-between gap-2 px-4 py-3 text-xs font-medium text-slate-800 select-none hover:bg-slate-100/70 dark:text-slate-200 dark:hover:bg-slate-900/60">
          <span class="flex items-center gap-2">
            <ChevronDown class="form-disclosure-chevron h-4 w-4 shrink-0 text-slate-500 dark:text-slate-400" />
            <span>{type === 'document' ? 'Document Details' : 'Warranty & Purchase Details'}</span>
          </span>
          {#if detailsFilledCount > 0}
            <span class="rounded-full bg-blue-50 px-2 py-0.5 text-[11px] font-medium text-blue-700 dark:bg-blue-950/60 dark:text-blue-300">
              {detailsFilledCount} filled
            </span>
          {:else}
            <span class="text-[11px] font-normal text-slate-500 dark:text-slate-400">
              {type === 'document' ? 'Issuer, #, issue date, URL' : 'Brand, serial, store, price'}
            </span>
          {/if}
        </summary>

        <div class="border-t border-slate-200/80 p-4 dark:border-slate-800">
          {#if type === 'document'}
            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label for="doc-issuer" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Issuer / Provider
                </label>
                <input
                  id="doc-issuer"
                  name="issuer"
                  type="text"
                  bind:value={issuer}
                  placeholder="e.g. Ministry of Interior"
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
                />
              </div>
              <div>
                <label for="doc-number" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Document / Policy #
                </label>
                <input
                  id="doc-number"
                  name="docNumber"
                  type="text"
                  autocorrect="off"
                  autocapitalize="none"
                  spellcheck="false"
                  bind:value={docNumber}
                  placeholder="Optional reference number"
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-mono-code dark:border-slate-700 dark:bg-slate-900"
                />
              </div>
              <div>
                <label for="doc-issued" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Issue Date
                </label>
                <DateInput
                  id="doc-issued"
                  name="issuedAt"
                  bind:value={issuedAt}
                  resetKey={formResetSeq}
                  inputClass="bg-white dark:bg-slate-900"
                  oninvalid={() => (detailsOpen = true)}
                />
              </div>
              <div>
                <label for="doc-renewal-url" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Renewal URL
                </label>
                <input
                  id="doc-renewal-url"
                  name="renewalUrl"
                  type="url"
                  autocorrect="off"
                  autocapitalize="none"
                  spellcheck="false"
                  oninvalid={() => (detailsOpen = true)}
                  bind:value={renewalUrl}
                  placeholder="https://..."
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
                />
              </div>
            </div>
          {:else}
            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label for="war-purchased" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Purchase Date
                </label>
                <DateInput
                  id="war-purchased"
                  name="purchasedAt"
                  bind:value={purchasedAt}
                  resetKey={formResetSeq}
                  inputClass="bg-white dark:bg-slate-900"
                  onchange={handlePurchaseOrMonthsChange}
                  oninvalid={() => (detailsOpen = true)}
                />
              </div>

              <div>
                <label for="war-months" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Warranty Duration (months)
                </label>
                <input
                  id="war-months"
                  name="warrantyMonths"
                  type="number"
                  inputmode="numeric"
                  min="0"
                  max="600"
                  oninvalid={() => (detailsOpen = true)}
                  bind:value={warrantyMonths}
                  oninput={handlePurchaseOrMonthsChange}
                  placeholder="e.g. 24"
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
                />
              </div>

              <div>
                <label for="war-brand" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Brand / Model
                </label>
                <input
                  id="war-brand"
                  name="brand"
                  type="text"
                  bind:value={brand}
                  placeholder="e.g. Apple / M4 Pro"
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
                />
              </div>
              <div>
                <label for="war-serial" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Serial Number
                </label>
                <input
                  id="war-serial"
                  name="serialNumber"
                  type="text"
                  autocorrect="off"
                  autocapitalize="none"
                  spellcheck="false"
                  bind:value={serialNumber}
                  placeholder="Serial / IMEI"
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-mono-code dark:border-slate-700 dark:bg-slate-900"
                />
              </div>
              <div>
                <label for="war-vendor" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                  Store / Vendor
                </label>
                <input
                  id="war-vendor"
                  name="vendor"
                  type="text"
                  bind:value={vendor}
                  placeholder="e.g. Amazon, Best Buy"
                  class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
                />
              </div>
              <div class="grid grid-cols-3 gap-2">
                <div class="col-span-2">
                  <label for="war-price" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                    Price
                  </label>
                  <input
                    id="war-price"
                    name="price"
                    type="number"
                    inputmode="decimal"
                    min="0"
                    step="0.01"
                    oninvalid={() => (detailsOpen = true)}
                    bind:value={priceInput}
                    placeholder="0.00"
                    class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
                  />
                </div>
                <div>
                  <label for="war-currency" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
                    Curr.
                  </label>
                  <input
                    id="war-currency"
                    name="currency"
                    type="text"
                    maxlength="5"
                    autocorrect="off"
                    autocapitalize="characters"
                    spellcheck="false"
                    bind:value={currency}
                    class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-sm uppercase dark:border-slate-700 dark:bg-slate-900"
                  />
                </div>
              </div>
            </div>
          {/if}
        </div>
      </details>

      <!-- Dropdown 2: More options (warning days, tags, notes) -->
      <details
        bind:open={optionsOpen}
        class="form-disclosure rounded-xl border border-slate-200 bg-slate-50/70 dark:border-slate-800 dark:bg-slate-950/50"
      >
        <summary class="flex cursor-pointer items-center justify-between gap-2 px-4 py-3 text-xs font-medium text-slate-800 select-none hover:bg-slate-100/70 dark:text-slate-200 dark:hover:bg-slate-900/60">
          <span class="flex items-center gap-2">
            <ChevronDown class="form-disclosure-chevron h-4 w-4 shrink-0 text-slate-500 dark:text-slate-400" />
            <span>More Options</span>
          </span>
          {#if optionsFilledCount > 0}
            <span class="rounded-full bg-blue-50 px-2 py-0.5 text-[11px] font-medium text-blue-700 dark:bg-blue-950/60 dark:text-blue-300">
              {optionsFilledCount} set
            </span>
          {:else}
            <span class="text-[11px] font-normal text-slate-500 dark:text-slate-400">
              Alerts, tags, notes
            </span>
          {/if}
        </summary>

        <div class="space-y-4 border-t border-slate-200/80 p-4 dark:border-slate-800">
          <!-- Custom Warning Lead Days Override -->
          <div>
            <label for="item-warning-days" class="block text-xs font-medium text-slate-700 dark:text-slate-300">
              Warning Lead Days Override (optional)
            </label>
            <input
              id="item-warning-days"
              name="warningDays"
              type="text"
              bind:value={warningDaysInput}
              aria-describedby="warning-days-help"
              placeholder={`Default: ${app.settings.defaultWarningDays.join(', ')}`}
              class="mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
            />
            <p id="warning-days-help" class="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
              Comma-separated days before expiry (e.g. <code class="font-mono-code">90, 30, 7</code> for passports). Blank uses global defaults ({app.settings.defaultWarningDays.join(', ')}d).
            </p>
          </div>

          <!-- Tags -->
          <div>
            <label for="item-tags-input" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Tags</label>
            <div class="mt-1.5 flex flex-wrap items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-2 has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-blue-600 dark:border-slate-700 dark:bg-slate-900 dark:has-[:focus-visible]:outline-blue-400">
              {#each selectedTags as t (t)}
                <span class="inline-flex items-center gap-1 rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-800 dark:bg-slate-800 dark:text-slate-200">
                  #{t}
                  <button
                    type="button"
                    onclick={() => removeTag(t)}
                    aria-label={`Remove tag ${t}`}
                    class="inline-flex min-h-5 min-w-5 items-center justify-center rounded text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-100"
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
                class="min-w-32 flex-1 bg-transparent text-sm outline-none placeholder:text-slate-400"
              />
            </div>
            {#if suggestedTags.length > 0}
              <div class="mt-1.5 flex flex-wrap gap-1">
                {#each suggestedTags as st (st.id)}
                  <button
                    type="button"
                    onclick={() => addTag(st.name)}
                    class="rounded border border-slate-200 px-1.5 py-0.5 text-[11px] text-slate-600 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-400 dark:hover:bg-slate-800"
                  >
                    + #{st.name}
                  </button>
                {/each}
              </div>
            {/if}
          </div>

          <!-- Notes -->
          <div>
            <label for="item-notes" class="block text-xs font-medium text-slate-700 dark:text-slate-300">Notes</label>
            <textarea
              id="item-notes"
              name="notes"
              rows="3"
              bind:value={notes}
              placeholder="Coverage details, claim instructions, storage location..."
              class="auto-size-textarea mt-1.5 block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-900"
            ></textarea>
          </div>
        </div>
      </details>
    </div>

    <footer class="flex items-center justify-end gap-2.5 border-t border-slate-200 px-5 py-3.5 dark:border-slate-800">
      <button
        type="button"
        disabled={saving}
        onclick={() => dialogEl?.close()}
        class="rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
      >
        Cancel
      </button>
      <button
        type="submit"
        disabled={saving || uploading}
        class="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 disabled:opacity-50 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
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

  <CameraCaptureModal
    open={cameraModalOpen}
    onCapture={(file) => {
      cameraModalOpen = false;
      void processScannedFile(file);
    }}
    onClose={() => (cameraModalOpen = false)}
    onFallbackFile={() => scanFileInputEl?.click()}
  />
</dialog>
