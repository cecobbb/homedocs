<script lang="ts">
  import { formatCountdown } from '../dates';
  import type { ComputedStatus } from '../types';

  interface Props {
    status: ComputedStatus;
    daysRemaining?: number;
    compact?: boolean;
  }

  let { status, daysRemaining, compact = false }: Props = $props();

  const label = $derived.by(() => {
    if (status === 'archived') return 'Archived';
    if (status === 'no_expiry') return 'Lifetime';
    return formatCountdown(daysRemaining);
  });

  const classes = $derived.by(() => {
    switch (status) {
      case 'expired':
        return 'bg-rose-50 text-rose-700 ring-rose-600/20 dark:bg-rose-950/60 dark:text-rose-300 dark:ring-rose-500/30';
      case 'expiring_soon':
        return 'bg-amber-50 text-amber-800 ring-amber-600/25 dark:bg-amber-950/60 dark:text-amber-300 dark:ring-amber-500/30';
      case 'active':
        return 'bg-emerald-50 text-emerald-700 ring-emerald-600/20 dark:bg-emerald-950/60 dark:text-emerald-300 dark:ring-emerald-500/30';
      case 'archived':
        return 'bg-slate-100 text-slate-600 ring-slate-500/20 dark:bg-slate-800/80 dark:text-slate-400 dark:ring-slate-600/30';
      default:
        return 'bg-slate-100 text-slate-700 ring-slate-500/20 dark:bg-slate-800/80 dark:text-slate-300 dark:ring-slate-600/30';
    }
  });

  const dotColor = $derived.by(() => {
    switch (status) {
      case 'expired':
        return 'bg-rose-500';
      case 'expiring_soon':
        return 'bg-amber-500';
      case 'active':
        return 'bg-emerald-500';
      case 'archived':
        return 'bg-slate-400';
      default:
        return 'bg-slate-400';
    }
  });
</script>

<span
  class="status-badge inline-flex items-center gap-1.5 rounded-full border border-transparent font-medium ring-1 ring-inset {compact
    ? 'px-2 py-0.5 text-xs'
    : 'px-2.5 py-0.5 text-xs'} {classes}"
>
  <span class="h-1.5 w-1.5 rounded-full {dotColor}" aria-hidden="true"></span>
  <span class="font-mono-code whitespace-nowrap">{label}</span>
</span>
