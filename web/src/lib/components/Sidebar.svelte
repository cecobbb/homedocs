<script lang="ts">
  import {
    Archive,
    Cloud,
    FileText,
    Files,
    HardDrive,
    LayoutDashboard,
    LogOut,
    Moon,
    Plus,
    Settings,
    ShieldCheck,
    Sun,
  } from '@lucide/svelte';
  import { api } from '../api';
  import { router } from '../router.svelte';
  import { app } from '../stores.svelte';
  import type { GDriveStatus } from '../types';

  interface Props {
    gdriveStatus?: GDriveStatus | null;
    onNewItem: (type?: 'document' | 'warranty') => void;
  }

  let { gdriveStatus = null, onNewItem }: Props = $props();

  const navItems = [
    { path: '/', label: 'Dashboard', icon: LayoutDashboard },
    { path: '/items', label: 'All Items', icon: Files },
    { path: '/documents', label: 'Documents', icon: FileText },
    { path: '/warranties', label: 'Warranties', icon: ShieldCheck },
    { path: '/archived', label: 'Archived', icon: Archive },
    { path: '/settings', label: 'Settings', icon: Settings },
  ];

  function isActive(path: string): boolean {
    if (path === '/') return router.pathname === '/';
    return router.pathname === path || router.pathname.startsWith(path + '/');
  }

  async function handleLogout() {
    try {
      await api.logout();
    } finally {
      app.auth = { ...app.auth, authenticated: false };
      router.navigate('/', true);
    }
  }
</script>

<!-- Desktop Sidebar -->
<aside
  aria-label="Primary navigation"
  class="hidden w-60 shrink-0 flex-col border-r border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-950 md:flex"
>
  <div class="flex h-14 items-center justify-between border-b border-zinc-200 px-4 dark:border-zinc-800">
    <a
      href="/"
      onclick={(e) => {
        e.preventDefault();
        router.navigate('/');
      }}
      class="flex items-center gap-2.5 font-semibold tracking-tight text-zinc-900 dark:text-zinc-100"
    >
      <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-zinc-900 text-xs font-bold text-white dark:bg-zinc-100 dark:text-zinc-900">
        H
      </span>
      <span class="text-sm">HomeDocs</span>
    </a>
    <button
      type="button"
      onclick={() => app.toggleThemeQuick()}
      title={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      aria-label={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      class="rounded-lg p-1.5 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
    >
      {#if app.isDark}
        <Sun class="h-4 w-4" />
      {:else}
        <Moon class="h-4 w-4" />
      {/if}
    </button>
  </div>

  <div class="p-3">
    <button
      type="button"
      onclick={() => onNewItem()}
      class="flex w-full items-center justify-center gap-2 rounded-lg bg-zinc-900 px-3 py-2 text-sm font-medium text-white shadow-xs transition-colors hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-200"
    >
      <Plus class="h-4 w-4" />
      <span>New Item</span>
    </button>
  </div>

  <nav class="flex-1 space-y-0.5 px-3 py-1">
    {#each navItems as item (item.path)}
      {@const active = isActive(item.path)}
      {@const Icon = item.icon}
      <a
        href={item.path}
        aria-current={active ? 'page' : undefined}
        onclick={(e) => {
          e.preventDefault();
          router.navigate(item.path);
        }}
        class="flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm font-medium transition-colors {active
          ? 'bg-zinc-100 text-zinc-900 dark:bg-zinc-800/80 dark:text-zinc-100'
          : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-900 dark:hover:text-zinc-200'}"
      >
        <Icon class="h-4 w-4 shrink-0 {active ? 'text-zinc-900 dark:text-zinc-100' : 'text-zinc-400 dark:text-zinc-500'}" />
        <span>{item.label}</span>
      </a>
    {/each}
  </nav>

  <div class="border-t border-zinc-200 p-3 dark:border-zinc-800">
    <a
      href="/settings"
      onclick={(e) => {
        e.preventDefault();
        router.navigate('/settings');
      }}
      class="mb-2 flex items-center gap-2 rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-2 text-xs text-zinc-600 hover:border-zinc-300 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-400 dark:hover:border-zinc-700"
    >
      {#if gdriveStatus?.connected}
        <Cloud class="h-3.5 w-3.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
        <span class="truncate">Drive: {gdriveStatus.email || 'Connected'}</span>
      {:else}
        <HardDrive class="h-3.5 w-3.5 shrink-0 text-zinc-400" />
        <span class="truncate">Storage: Local fallback</span>
      {/if}
    </a>

    <div class="flex items-center justify-between px-1 py-1">
      <span class="truncate text-xs font-medium text-zinc-500 dark:text-zinc-400">
        {app.auth.username || 'Household'}
      </span>
      <button
        type="button"
        onclick={handleLogout}
        title="Sign out"
        aria-label="Sign out"
        class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
      >
        <LogOut class="h-3.5 w-3.5" />
        <span>Sign out</span>
      </button>
    </div>
  </div>
</aside>

<!-- Mobile Top Header -->
<header class="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-zinc-200 bg-white/95 px-4 backdrop-blur-sm dark:border-zinc-800 dark:bg-zinc-950/95 md:hidden">
  <a
    href="/"
    onclick={(e) => {
      e.preventDefault();
      router.navigate('/');
    }}
    class="flex items-center gap-2 font-semibold text-zinc-900 dark:text-zinc-100"
  >
    <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-zinc-900 text-xs font-bold text-white dark:bg-zinc-100 dark:text-zinc-900">
      H
    </span>
    <span class="text-sm">HomeDocs</span>
  </a>

  <div class="flex items-center gap-2">
    <button
      type="button"
      onclick={() => app.toggleThemeQuick()}
      aria-label={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      class="rounded-lg p-2 text-zinc-500 hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
    >
      {#if app.isDark}
        <Sun class="h-4 w-4" />
      {:else}
        <Moon class="h-4 w-4" />
      {/if}
    </button>
    <button
      type="button"
      onclick={() => onNewItem()}
      class="inline-flex items-center gap-1 rounded-lg bg-zinc-900 px-3 py-1.5 text-xs font-medium text-white dark:bg-zinc-100 dark:text-zinc-900"
    >
      <Plus class="h-3.5 w-3.5" />
      <span>Add</span>
    </button>
  </div>
</header>

<!-- Mobile Bottom Navigation -->
<nav
  aria-label="Mobile navigation"
  class="fixed inset-x-0 bottom-0 z-30 flex items-center justify-around border-t border-zinc-200 bg-white/95 px-1 py-1.5 backdrop-blur-sm dark:border-zinc-800 dark:bg-zinc-950/95 md:hidden"
>
  {#each navItems.filter((n) => n.path !== '/archived') as item (item.path)}
    {@const active = isActive(item.path)}
    {@const Icon = item.icon}
    <a
      href={item.path}
      aria-current={active ? 'page' : undefined}
      onclick={(e) => {
        e.preventDefault();
        router.navigate(item.path);
      }}
      class="flex flex-col items-center gap-0.5 rounded-md px-2 py-1 text-[11px] font-medium {active
        ? 'text-zinc-900 dark:text-zinc-100'
        : 'text-zinc-500 dark:text-zinc-400'}"
    >
      <Icon class="h-4 w-4" />
      <span>{item.label === 'All Items' ? 'Items' : item.label}</span>
    </a>
  {/each}
</nav>
