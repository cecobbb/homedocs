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
  import BrandLogo from './BrandLogo.svelte';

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
  aria-label="Sidebar"
  class="hidden w-60 shrink-0 flex-col border-r border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900 md:flex"
>
  <div class="flex h-14 items-center justify-between border-b border-slate-200 px-4 dark:border-slate-800">
    <a
      href="/"
      aria-label="HomeDocs Dashboard"
      onclick={(e) => {
        e.preventDefault();
        router.navigate('/');
      }}
      class="rounded-lg py-0.5 transition-opacity hover:opacity-90"
    >
      <BrandLogo variant="horizontal" size="sm" />
    </a>
    <button
      type="button"
      onclick={() => app.toggleThemeQuick()}
      title={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      aria-label={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      class="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white"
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
      class="flex w-full items-center justify-center gap-2 rounded-lg bg-blue-600 px-3 py-2 text-sm font-medium text-white shadow-xs shadow-blue-600/20 transition-colors hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
    >
      <Plus class="h-4 w-4" />
      <span>New Item</span>
    </button>
  </div>

  <nav aria-label="Primary" class="flex-1 space-y-0.5 px-3 py-1">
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
          ? 'bg-blue-50 text-blue-700 dark:bg-blue-500/15 dark:text-blue-300'
          : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800/60 dark:hover:text-slate-100'}"
      >
        <Icon class="h-4 w-4 shrink-0 {active ? 'text-blue-600 dark:text-blue-400' : 'text-slate-400 dark:text-slate-500'}" />
        <span>{item.label}</span>
      </a>
    {/each}
  </nav>

  <div class="border-t border-slate-200 p-3 dark:border-slate-800">
    <a
      href="/settings"
      onclick={(e) => {
        e.preventDefault();
        router.navigate('/settings');
      }}
      class="mb-2 flex items-center gap-2 rounded-lg border px-2.5 py-2 text-xs transition-colors {gdriveStatus?.connected
        ? 'border-emerald-200/80 bg-emerald-50/70 text-emerald-800 hover:border-emerald-300 dark:border-emerald-900/60 dark:bg-emerald-950/30 dark:text-emerald-300 dark:hover:border-emerald-800'
        : 'border-slate-200 bg-slate-50 text-slate-600 hover:border-slate-300 dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-400 dark:hover:border-slate-700'}"
    >
      {#if gdriveStatus?.connected}
        <Cloud class="h-3.5 w-3.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
        <span class="truncate">Drive: {gdriveStatus.email || 'Connected'}</span>
      {:else}
        <HardDrive class="h-3.5 w-3.5 shrink-0 text-slate-400" />
        <span class="truncate">Storage: Local fallback</span>
      {/if}
    </a>

    <div class="flex items-center justify-between px-1 py-1">
      <span class="truncate text-xs font-medium text-slate-500 dark:text-slate-400">
        {app.auth.username || 'Household'}
      </span>
      <button
        type="button"
        onclick={handleLogout}
        class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-slate-500 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white"
      >
        <LogOut class="h-3.5 w-3.5" />
        <span>Sign out</span>
      </button>
    </div>
  </div>
</aside>

<!-- Mobile Top Header -->
<header class="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-slate-200 bg-white/95 px-4 backdrop-blur-sm dark:border-slate-800 dark:bg-slate-900/95 md:hidden">
  <a
    href="/"
    aria-label="HomeDocs Dashboard"
    onclick={(e) => {
      e.preventDefault();
      router.navigate('/');
    }}
    class="rounded-lg py-0.5"
  >
    <BrandLogo variant="horizontal" size="sm" />
  </a>

  <div class="flex items-center gap-2">
    <button
      type="button"
      onclick={() => app.toggleThemeQuick()}
      aria-label={app.isDark ? 'Switch to light theme' : 'Switch to dark theme'}
      class="rounded-lg p-2 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800"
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
      class="inline-flex items-center gap-1 rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
    >
      <Plus class="h-3.5 w-3.5" />
      <span>Add</span>
    </button>
  </div>
</header>

<!-- Mobile Bottom Navigation -->
<nav
  aria-label="Mobile"
  class="fixed inset-x-0 bottom-0 z-30 flex items-center justify-around border-t border-slate-200 bg-white/95 px-1 py-1.5 backdrop-blur-sm dark:border-slate-800 dark:bg-slate-900/95 md:hidden"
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
        ? 'text-blue-600 dark:text-blue-400'
        : 'text-slate-500 dark:text-slate-400'}"
    >
      <Icon class="h-4 w-4" />
      <span>{item.label === 'All Items' ? 'Items' : item.label}</span>
    </a>
  {/each}
</nav>
