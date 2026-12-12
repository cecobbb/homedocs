<script lang="ts">
  import { FileText, ShieldCheck } from '@lucide/svelte';
  import { resolveCategoryIcon } from '../categoryIcons';
  import type { Category, ItemType } from '../types';

  interface Props {
    category?: Category | null;
    itemType?: ItemType;
    size?: 'xs' | 'sm' | 'md' | 'lg';
    class?: string;
  }

  let { category = null, itemType = 'document', size = 'md', class: extraClass = '' }: Props = $props();

  const sizeMap = {
    xs: { box: 'h-4 w-4 rounded-[4px]', px: 16, svg: 'h-2.5 w-2.5' },
    sm: { box: 'h-6 w-6 rounded-md', px: 24, svg: 'h-3.5 w-3.5' },
    md: { box: 'h-8 w-8 rounded-lg', px: 32, svg: 'h-4 w-4' },
    lg: { box: 'h-9 w-9 rounded-lg', px: 36, svg: 'h-4 w-4' },
  } as const;

  const icon = $derived(resolveCategoryIcon(category));
  const dims = $derived(sizeMap[size]);
</script>

{#if icon}
  <span
    class="inline-flex shrink-0 overflow-hidden ring-1 ring-inset ring-black/10 dark:ring-white/15 {dims.box} {extraClass}"
  >
    <img
      src={icon.src1x}
      srcset="{icon.src1x} 1x, {icon.src2x} 2x"
      width={dims.px}
      height={dims.px}
      alt=""
      aria-hidden="true"
      decoding="async"
      class="h-full w-full object-cover"
    />
  </span>
{:else}
  <span
    aria-hidden="true"
    class="inline-flex shrink-0 items-center justify-center border {dims.box} {itemType === 'document'
      ? 'border-blue-100 bg-blue-50/80 text-blue-600 dark:border-blue-900/60 dark:bg-blue-950/40 dark:text-blue-400'
      : 'border-amber-100 bg-amber-50/80 text-amber-600 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-400'} {extraClass}"
  >
    {#if itemType === 'document'}
      <FileText class={dims.svg} />
    {:else}
      <ShieldCheck class={dims.svg} />
    {/if}
  </span>
{/if}
