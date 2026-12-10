<script lang="ts">
  import { tick } from 'svelte';
  import { app } from '../stores.svelte';

  let { ...rest } = $props();
  let popoverEl: HTMLDivElement | undefined = $state();
  let lastCount = 0;

  $effect(() => {
    const count = app.toasts.length;
    const el = popoverEl;
    if (!el || !Object.hasOwn(HTMLElement.prototype, 'popover')) {
      lastCount = count;
      return;
    }

    try {
      const isOpen = el.matches(':popover-open');
      if (count > 0) {
        if (isOpen && count > lastCount) {
          el.hidePopover();
          el.showPopover();
        } else if (!isOpen) {
          el.showPopover();
        }
      } else if (isOpen) {
        el.hidePopover();
      }
    } catch {
      // Ignore popover state errors in transitional DOM states
    }
    lastCount = count;
  });

  async function handleDismiss(id: number, idx: number) {
    const hadMore = app.toasts.length > 1;
    const nextTargetIdx = idx < app.toasts.length - 1 ? idx : idx - 1;
    app.dismissToast(id);
    if (hadMore && popoverEl) {
      await tick();
      const buttons = popoverEl.querySelectorAll<HTMLButtonElement>('button[data-toast-dismiss]');
      buttons[nextTargetIdx]?.focus();
    }
  }
</script>

<div role="region" aria-label="Notifications" {...rest}>
  <div class="sr-only" aria-live="polite" aria-atomic="true">
    {app.liveAnnouncement}
  </div>

  <div
    bind:this={popoverEl}
    popover="manual"
    class="toast-popover pointer-events-none flex flex-col gap-2"
  >
    {#each app.toasts as toast, idx (toast.id)}
      <div
        role="group"
        aria-label="Notification"
        onpointerenter={() => app.pauseToast(toast.id)}
        onpointerleave={() => app.resumeToast(toast.id)}
        onfocusin={() => app.pauseToast(toast.id)}
        onfocusout={() => app.resumeToast(toast.id)}
        class="pointer-events-auto flex items-center justify-between gap-3 rounded-lg border px-3.5 py-2.5 text-sm shadow-lg transition-colors {toast.tone ===
        'error'
          ? 'border-rose-200 bg-rose-50 text-rose-900 dark:border-rose-800 dark:bg-rose-950 dark:text-rose-100'
          : toast.tone === 'success'
            ? 'border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-100'
            : 'border-slate-200 bg-white text-slate-900 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100'}"
      >
        <span>{toast.message}</span>
        <button
          type="button"
          data-toast-dismiss
          onclick={() => handleDismiss(toast.id, idx)}
          class="inline-flex min-h-6 min-w-6 shrink-0 items-center justify-center rounded p-1 text-xs opacity-70 hover:opacity-100"
          aria-label="Dismiss notification"
        >
          ✕
        </button>
      </div>
    {/each}
  </div>
</div>
