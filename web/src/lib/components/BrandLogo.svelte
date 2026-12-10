<script lang="ts">
  interface Props {
    variant?: 'horizontal' | 'vertical' | 'mark';
    size?: 'sm' | 'md' | 'lg';
    showSubtitle?: boolean;
    class?: string;
  }

  let {
    variant = 'horizontal',
    size = 'md',
    showSubtitle = false,
    class: className = '',
  }: Props = $props();

  const iconSizes = {
    sm: 'h-8 w-8',
    md: 'h-10 w-10',
    lg: 'h-16 w-16',
  };

  const wordmarkSizes = {
    sm: 'text-[15px]',
    md: 'text-lg',
    lg: 'text-2xl',
  };
</script>

{#snippet logoMark(cls: string)}
  <svg
    viewBox="0 0 64 64"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
    class={cls}
  >
    <!-- House silhouette with chimney on left roof slope (Deep Navy light / Crisp White dark) -->
    <path
      d="M32 6L9 25.5H15V46.5C15 47.6 15.9 48.5 17 48.5H23V27.5L32 19.8L41 27.5V29H49V25.5H55L32 6Z"
      class="fill-slate-900 dark:fill-white"
    />
    <path
      d="M15 11H20.5V19.5L15 24.2V11Z"
      class="fill-slate-900 dark:fill-white"
    />

    <!-- Inner document page -->
    <path
      d="M23.5 23.5H36.5L43.5 30.5V48.5H23.5V23.5Z"
      class="fill-white dark:fill-slate-900"
    />
    <!-- Folded top-right document corner -->
    <path
      d="M36.5 23.5V30.5H43.5L36.5 23.5Z"
      class="fill-blue-600 dark:fill-blue-400"
    />
    <!-- Document lines -->
    <rect x="27" y="32" width="11" height="2.4" rx="1.2" class="fill-blue-600 dark:fill-blue-400" />
    <rect x="27" y="36.8" width="12.5" height="2.4" rx="1.2" class="fill-blue-600 dark:fill-blue-400" />
    <rect x="27" y="41.6" width="9" height="2.4" rx="1.2" class="fill-blue-600 dark:fill-blue-400" />

    <!-- Vibrant Emerald Green lower-right accent ribbon -->
    <path
      d="M28.5 54.5C36.5 52.8 43.2 48.2 47.5 41.5L49 46.5C44.5 52.2 37.5 55.6 28.5 55.8V54.5Z"
      fill="#10B981"
    />
    <!-- Bottom-right Tech Blue base wedge beneath emerald -->
    <path
      d="M35.5 55.8C41.8 54.5 46.2 51.4 49 46.5V54C49 55.1 48.1 56 47 56H35.5V55.8Z"
      class="fill-blue-600 dark:fill-blue-500"
    />

    <!-- Sweeping Tech Blue orbital swoosh -->
    <path
      d="M10.5 44.5C8.2 50.8 14.8 56.2 26.2 54.8C38.4 53.3 50.6 43.8 54.4 31.2C56.2 25.3 54.5 20.6 49.4 18.4C52.6 21.5 52.9 26.2 50.7 31.6C46.5 41.8 35.8 50.1 25.2 51.6C16.2 52.9 11.4 49.1 12.2 43.8L10.5 44.5Z"
      class="fill-blue-600 dark:fill-blue-500"
    />
  </svg>
{/snippet}

{#if variant === 'mark'}
  {@render logoMark(`${iconSizes[size]} shrink-0 ${className}`)}
{:else if variant === 'vertical'}
  <div class="inline-flex flex-col items-center text-center {className}">
    {@render logoMark(iconSizes[size])}
    <span class="mt-2 font-bold tracking-tight {wordmarkSizes[size]}">
      <span class="text-slate-900 dark:text-white">Home</span><span class="text-blue-600 dark:text-blue-400">Docs</span>
    </span>
    {#if showSubtitle}
      <span class="mt-0.5 text-[10px] font-semibold tracking-[0.14em] text-slate-500 uppercase dark:text-slate-400">
        Document &amp; Warranty Tracker
      </span>
    {/if}
  </div>
{:else}
  <div class="inline-flex items-center gap-2.5 {className}">
    {@render logoMark(`${iconSizes[size]} shrink-0`)}
    <div class="flex flex-col leading-none">
      <span class="font-bold tracking-tight {wordmarkSizes[size]}">
        <span class="text-slate-900 dark:text-white">Home</span><span class="text-blue-600 dark:text-blue-400">Docs</span>
      </span>
      {#if showSubtitle}
        <span class="mt-0.5 text-[9px] font-semibold tracking-[0.1em] text-slate-500 uppercase dark:text-slate-400">
          Document &amp; Warranty Tracker
        </span>
      {/if}
    </div>
  </div>
{/if}
