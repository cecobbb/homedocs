import type {
  AIScanResponse,
  AppSettings,
  Attachment,
  AuthStatus,
  Category,
  DashboardResponse,
  GDriveStatus,
  Item,
  ItemPayload,
  ScanStatus,
  Tag,
} from './types';

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

let unauthorizedHandler: (() => void) | null = null;
export function setUnauthorizedHandler(fn: () => void) {
  unauthorizedHandler = fn;
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const method = (init.method ?? 'GET').toUpperCase();
  if (method !== 'GET' && method !== 'HEAD') {
    headers.set('X-Requested-With', 'HomeDocs');
  }
  if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(path, {
    ...init,
    headers,
    credentials: 'same-origin',
  });

  if (res.status === 401 && !path.startsWith('/api/v1/auth/')) {
    unauthorizedHandler?.();
  }

  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }

  if (!res.ok) {
    const errMsg =
      typeof data === 'object' && data !== null && 'error' in data
        ? String((data as { error: unknown }).error)
        : `Request failed (${res.status})`;
    throw new ApiError(res.status, errMsg);
  }

  return data as T;
}

export const api = {
  authStatus: () => request<AuthStatus>('/api/v1/auth/status'),
  setup: (username: string, password: string) =>
    request<AuthStatus>('/api/v1/auth/setup', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  login: (username: string, password: string) =>
    request<AuthStatus>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  logout: () => request<{ ok: boolean }>('/api/v1/auth/logout', { method: 'POST' }),
  changePassword: (currentPassword: string, newPassword: string) =>
    request<{ ok: boolean }>('/api/v1/auth/password', {
      method: 'PUT',
      body: JSON.stringify({ currentPassword, newPassword }),
    }),

  dashboard: () => request<DashboardResponse>('/api/v1/dashboard'),

  listItems: (params: Record<string, string | undefined> = {}) => {
    const usp = new URLSearchParams();
    for (const [k, v] of Object.entries(params)) {
      if (v) usp.set(k, v);
    }
    const qs = usp.toString();
    return request<{ items: Item[] }>(`/api/v1/items${qs ? `?${qs}` : ''}`);
  },
  getItem: (id: string) => request<Item>(`/api/v1/items/${encodeURIComponent(id)}`),
  createItem: (payload: ItemPayload) =>
    request<Item>('/api/v1/items', { method: 'POST', body: JSON.stringify(payload) }),
  updateItem: (id: string, payload: ItemPayload) =>
    request<Item>(`/api/v1/items/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  deleteItem: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/items/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  archiveItem: (id: string, archived: boolean) =>
    request<Item>(`/api/v1/items/${encodeURIComponent(id)}/archive`, {
      method: 'POST',
      body: JSON.stringify({ archived }),
    }),
  renewItem: (id: string, payload: ItemPayload) =>
    request<Item>(`/api/v1/items/${encodeURIComponent(id)}/renew`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  uploadAttachment: (itemId: string, file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    return request<Attachment>(`/api/v1/items/${encodeURIComponent(itemId)}/attachments`, {
      method: 'POST',
      body: fd,
    });
  },
  deleteAttachment: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/attachments/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
  attachmentUrl: (id: string, download = false) =>
    `/api/v1/attachments/${encodeURIComponent(id)}/content${download ? '?download=1' : ''}`,

  listCategories: () => request<{ categories: Category[] }>('/api/v1/categories'),
  createCategory: (input: { name: string; itemType: string; color: string; icon?: string }) =>
    request<Category>('/api/v1/categories', { method: 'POST', body: JSON.stringify(input) }),
  updateCategory: (id: string, input: { name: string; itemType: string; color: string; icon?: string }) =>
    request<Category>(`/api/v1/categories/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    }),
  deleteCategory: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/categories/${encodeURIComponent(id)}`, { method: 'DELETE' }),

  listTags: () => request<{ tags: Tag[] }>('/api/v1/tags'),
  deleteTag: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/tags/${encodeURIComponent(id)}`, { method: 'DELETE' }),

  getSettings: () => request<AppSettings>('/api/v1/settings'),
  updateSettings: (settings: AppSettings) =>
    request<AppSettings>('/api/v1/settings', { method: 'PUT', body: JSON.stringify(settings) }),

  gdriveStatus: () => request<GDriveStatus>('/api/v1/gdrive/status'),
  gdriveAuthUrl: () => request<{ url: string }>('/api/v1/gdrive/auth-url'),
  gdriveDisconnect: () => request<{ ok: boolean }>('/api/v1/gdrive/disconnect', { method: 'POST' }),
  gdriveMigrateLocal: () => request<{ migrated: number }>('/api/v1/gdrive/migrate-local', { method: 'POST' }),

  scanStatus: () => request<ScanStatus>('/api/v1/scan/status'),
  scanDocument: (file: File, signal?: AbortSignal) => {
    const fd = new FormData();
    fd.append('file', file);
    return request<AIScanResponse>('/api/v1/scan', {
      method: 'POST',
      body: fd,
      signal,
    });
  },
};
