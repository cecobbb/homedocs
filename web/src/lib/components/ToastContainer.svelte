<script lang="ts">
  import { app } from '../stores.svelte';

  let { ...rest } = $props();
</script>

{#if app.toasts.length > 0}
  <div
    class="pointer-events-none fixed right-4 bottom-20 z-50 flex max-w-sm flex-col gap-2 sm:bottom-5"
    aria-live="polite"
    {...rest}
  >
    {#each app.toasts as toast (toast.id)}
      <div
        class="pointer-events-auto flex items-center justify-between gap-3 rounded-lg border px-3.5 py-2.5 text-sm shadow-lg transition-all {toast.tone ===
        'error'
          ? 'border-rose-200 bg-rose-50 text-rose-900 dark:border-rose-800 dark:bg-rose-950 dark:text-rose-100'
          : toast.tone === 'success'
            ? 'border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-100'
            : 'border-zinc-200 bg-white text-zinc-900 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100'}"
      >
        <span>{toast.message}</span>
        <button
          type="button"
          onclick={() => app.dismissToast(toast.id)}
          class="rounded p-0.5 text-xs opacity-60 hover:opacity-100"
          aria-label="Dismiss notification"
        >
          ✕
        </button>
      </div>
    {/each}
  </div>
{/if}
