<script lang="ts">
  import { api } from '../api';
  import { formatBytes } from '../dates';
  import type { Attachment } from '../types';

  interface Props {
    attachment: Attachment | null;
    onClose: () => void;
  }

  let { attachment, onClose }: Props = $props();

  let dialogEl: HTMLDialogElement | undefined = $state();
  let pressedOutside = false;

  $effect(() => {
    const el = dialogEl;
    if (!el) return;
    if (attachment && !el.open) {
      el.showModal();
    } else if (!attachment && el.open) {
      el.close();
    }
  });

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
    if (attachment) onClose();
  }

  const isImage = $derived(attachment?.mimeType.startsWith('image/') ?? false);
  const isInlineFrame = $derived(
    attachment ? attachment.mimeType === 'application/pdf' || attachment.mimeType.startsWith('text/') : false,
  );
</script>

<!-- svelte-ignore a11y_autofocus -->
<dialog
  bind:this={dialogEl}
  aria-labelledby="preview-dialog-title"
  closedby="any"
  onclose={handleClose}
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  class="m-auto h-[min(90vh,52rem)] w-[min(95vw,64rem)] rounded-xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100"
>
  {#if attachment}
    <div class="flex h-full flex-col">
      <header class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 px-4 py-3 dark:border-slate-800">
        <div class="min-w-0">
          <h1 id="preview-dialog-title" class="truncate text-sm font-semibold">{attachment.fileName}</h1>
          <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
            {formatBytes(attachment.sizeBytes)} · {attachment.mimeType} ·
            {attachment.storageBackend === 'gdrive' ? 'Stored in Google Drive' : 'Stored locally'}
          </p>
        </div>
        <div class="flex items-center gap-2">
          {#if attachment.driveWebViewLink}
            <a
              href={attachment.driveWebViewLink}
              target="_blank"
              rel="noopener noreferrer"
              class="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
            >
              Open in Google Drive ↗
            </a>
          {/if}
          <a
            href={api.attachmentUrl(attachment.id, true)}
            class="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
          >
            Download
          </a>
          <button
            type="button"
            autofocus
            onclick={() => dialogEl?.close()}
            class="rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
          >
            Close
          </button>
        </div>
      </header>

      <div class="flex flex-1 items-center justify-center overflow-auto bg-slate-100 p-4 dark:bg-[#0B1120]">
        {#if isImage}
          <img
            src={api.attachmentUrl(attachment.id, false)}
            alt={attachment.fileName}
            class="max-h-full max-w-full rounded-lg object-contain shadow-sm"
          />
        {:else if isInlineFrame}
          <iframe
            src={api.attachmentUrl(attachment.id, false)}
            title={attachment.fileName}
            class="h-full w-full rounded-lg border border-slate-200 bg-white dark:border-slate-800"
          ></iframe>
        {:else}
          <div class="max-w-md rounded-xl border border-slate-200 bg-white p-6 text-center dark:border-slate-800 dark:bg-slate-900">
            <p class="text-sm font-medium">Inline preview is not available for {attachment.mimeType}</p>
            <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
              Download the file or open it directly in Google Drive.
            </p>
            <a
              href={api.attachmentUrl(attachment.id, true)}
              class="mt-4 inline-block rounded-lg bg-blue-600 px-4 py-2 text-xs font-medium text-white hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
            >
              Download {attachment.fileName}
            </a>
          </div>
        {/if}
      </div>
    </div>
  {/if}
</dialog>
