<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError } from './lib/api';
  import ConfirmDialog from './lib/components/ConfirmDialog.svelte';
  import FilePreviewModal from './lib/components/FilePreviewModal.svelte';
  import ItemDetailDrawer from './lib/components/ItemDetailDrawer.svelte';
  import ItemFormDrawer from './lib/components/ItemFormDrawer.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import ToastContainer from './lib/components/ToastContainer.svelte';
  import { router } from './lib/router.svelte';
  import { app } from './lib/stores.svelte';
  import type { Attachment, GDriveStatus, Item, ItemType } from './lib/types';
  import AuthView from './views/AuthView.svelte';
  import DashboardView from './views/DashboardView.svelte';
  import ItemsView from './views/ItemsView.svelte';
  import SettingsView from './views/SettingsView.svelte';

  let gdriveStatus = $state<GDriveStatus | null>(null);

  // Drawers & Modals state
  let formOpen = $state(false);
  let formMode = $state<'create' | 'edit' | 'renew'>('create');
  let formInitialType = $state<ItemType>('document');
  let formItem = $state<Item | null>(null);

  let selectedItem = $state<Item | null>(null);
  let previewAttachment = $state<Attachment | null>(null);

  let confirmState = $state<{
    open: boolean;
    title: string;
    message: string;
    confirmLabel: string;
    destructive: boolean;
    busy: boolean;
    action: (() => Promise<void>) | null;
  }>({
    open: false,
    title: '',
    message: '',
    confirmLabel: 'Confirm',
    destructive: false,
    busy: false,
    action: null,
  });

  onMount(async () => {
    await app.initAuth();
  });

  $effect(() => {
    if (typeof document === 'undefined') return;
    if (!app.authLoaded) {
      document.title = 'HomeDocs';
      return;
    }
    if (!app.auth.authenticated) {
      document.title = app.auth.setupComplete ? 'Sign in | HomeDocs' : 'Set up Vault | HomeDocs';
      return;
    }
    const routeTitles: Record<string, string> = {
      '/': 'Dashboard | HomeDocs',
      '/items': 'All Items | HomeDocs',
      '/documents': 'Documents | HomeDocs',
      '/warranties': 'Warranties | HomeDocs',
      '/archived': 'Archived Items | HomeDocs',
      '/settings': 'Settings | HomeDocs',
    };
    document.title = routeTitles[router.pathname] ?? 'Dashboard | HomeDocs';
  });

  $effect(() => {
    if (app.auth.authenticated) {
      void app.dataRevision;
      api
        .gdriveStatus()
        .then((st) => (gdriveStatus = st))
        .catch(() => {});
    }
  });

  function openNewItem(type: ItemType = 'document') {
    formMode = 'create';
    formInitialType = type;
    formItem = null;
    formOpen = true;
  }

  function openEditItem(item: Item) {
    formMode = 'edit';
    formInitialType = item.type;
    formItem = item;
    formOpen = true;
  }

  function openRenewItem(item: Item) {
    formMode = 'renew';
    formInitialType = item.type;
    formItem = item;
    formOpen = true;
  }

  async function selectItemById(id: string) {
    try {
      const full = await api.getItem(id);
      selectedItem = full;
    } catch (err) {
      app.notify(err instanceof ApiError ? err.message : 'Failed to load item', 'error');
    }
  }

  function requestDeleteItem(item: Item) {
    const driveHint = (item.attachments ?? []).some((a) => a.storageBackend === 'gdrive')
      ? ' Attached Google Drive files will be moved to Google Drive Trash (recoverable for 30 days).'
      : '';
    confirmState = {
      open: true,
      title: `Delete "${item.title}"?`,
      message: `This will permanently remove the item record from your database.${driveHint}`,
      confirmLabel: 'Delete Item',
      destructive: true,
      busy: false,
      action: async () => {
        await api.deleteItem(item.id);
        if (selectedItem?.id === item.id) {
          selectedItem = null;
        }
        app.bumpRevision();
        app.notify('Item deleted', 'info');
      },
    };
  }

  function requestDeleteAttachment(att: Attachment) {
    const driveHint =
      att.storageBackend === 'gdrive'
        ? ' This moves the file to Google Drive Trash (recoverable for 30 days).'
        : ' This removes the local file from disk.';
    confirmState = {
      open: true,
      title: `Delete "${att.fileName}"?`,
      message: `Remove this attachment from the item.${driveHint}`,
      confirmLabel: 'Delete Attachment',
      destructive: true,
      busy: false,
      action: async () => {
        await api.deleteAttachment(att.id);
        if (selectedItem) {
          selectedItem = await api.getItem(selectedItem.id);
        }
        app.bumpRevision();
        app.notify('Attachment deleted', 'info');
      },
    };
  }

  async function executeConfirm() {
    const action = confirmState.action;
    if (!action || confirmState.busy) return;
    confirmState = { ...confirmState, busy: true };
    try {
      await action();
      confirmState = { ...confirmState, open: false, busy: false, action: null };
    } catch (err) {
      confirmState = { ...confirmState, busy: false };
      app.notify(err instanceof ApiError ? err.message : 'Action failed', 'error');
    }
  }
</script>

{#if !app.authLoaded}
  <div class="flex min-h-dvh items-center justify-center bg-slate-50 text-sm text-slate-500 dark:bg-[#0B1120] dark:text-slate-400">
    Loading HomeDocs...
  </div>
{:else if !app.auth.authenticated}
  <AuthView />
{:else}
  <a href="#main-content" class="skip-link">Skip to main content</a>
  <div class="flex min-h-dvh flex-col bg-slate-50 dark:bg-[#0B1120] md:flex-row">
    <Sidebar {gdriveStatus} onNewItem={openNewItem} />

    <main id="main-content" tabindex="-1" class="flex-1 px-4 py-6 pb-24 outline-none sm:px-8 md:py-8 md:pb-10">
      {#if router.pathname === '/' || router.pathname === ''}
        <DashboardView
          onNewItem={openNewItem}
          onSelectItem={(it) => selectItemById(it.id)}
          onRenewItem={openRenewItem}
          onPreviewAttachment={(att) => (previewAttachment = att)}
        />
      {:else if router.pathname === '/items'}
        <ItemsView
          viewMode="all"
          onNewItem={openNewItem}
          onSelectItem={(it) => selectItemById(it.id)}
          onPreviewAttachment={(att) => (previewAttachment = att)}
        />
      {:else if router.pathname === '/documents'}
        <ItemsView
          viewMode="document"
          onNewItem={openNewItem}
          onSelectItem={(it) => selectItemById(it.id)}
          onPreviewAttachment={(att) => (previewAttachment = att)}
        />
      {:else if router.pathname === '/warranties'}
        <ItemsView
          viewMode="warranty"
          onNewItem={openNewItem}
          onSelectItem={(it) => selectItemById(it.id)}
          onPreviewAttachment={(att) => (previewAttachment = att)}
        />
      {:else if router.pathname === '/archived'}
        <ItemsView
          viewMode="archived"
          onNewItem={openNewItem}
          onSelectItem={(it) => selectItemById(it.id)}
          onPreviewAttachment={(att) => (previewAttachment = att)}
        />
      {:else if router.pathname === '/settings'}
        <SettingsView />
      {:else}
        <DashboardView
          onNewItem={openNewItem}
          onSelectItem={(it) => selectItemById(it.id)}
          onRenewItem={openRenewItem}
          onPreviewAttachment={(att) => (previewAttachment = att)}
        />
      {/if}
    </main>
  </div>

  <ItemFormDrawer
    open={formOpen}
    mode={formMode}
    initialType={formInitialType}
    item={formItem}
    onClose={() => (formOpen = false)}
    onSaved={(saved) => {
      formOpen = false;
      selectedItem = saved;
    }}
  />

  <ItemDetailDrawer
    item={selectedItem}
    onClose={() => (selectedItem = null)}
    onEdit={openEditItem}
    onRenew={openRenewItem}
    onPreview={(att) => (previewAttachment = att)}
    onSelectRelated={selectItemById}
    onRequestDeleteItem={requestDeleteItem}
    onRequestDeleteAttachment={requestDeleteAttachment}
    onItemUpdated={(updated) => (selectedItem = updated)}
  />

  <FilePreviewModal attachment={previewAttachment} onClose={() => (previewAttachment = null)} />

  <ConfirmDialog
    open={confirmState.open}
    title={confirmState.title}
    message={confirmState.message}
    confirmLabel={confirmState.confirmLabel}
    destructive={confirmState.destructive}
    busy={confirmState.busy}
    onConfirm={executeConfirm}
    onCancel={() => (confirmState = { ...confirmState, open: false, action: null })}
  />
{/if}

<ToastContainer />
