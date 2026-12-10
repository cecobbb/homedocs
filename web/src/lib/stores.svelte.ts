import { api, setUnauthorizedHandler } from './api';
import type { AppSettings, AuthStatus, Category, Tag } from './types';

export type ThemePref = 'system' | 'light' | 'dark';

export interface ToastItem {
  id: number;
  message: string;
  tone: 'success' | 'error' | 'info';
}

class AppState {
  auth = $state<AuthStatus>({ setupComplete: true, authenticated: false });
  authLoaded = $state(false);
  settings = $state<AppSettings>({
    defaultWarningDays: [30, 7, 1],
    defaultCurrency: 'USD',
    timezone: 'UTC',
  });
  categories = $state<Category[]>([]);
  tags = $state<Tag[]>([]);
  toasts = $state<ToastItem[]>([]);
  themePref = $state<ThemePref>('system');
  systemDark = $state(false);
  dataRevision = $state(0);

  private toastSeq = 0;

  constructor() {
    setUnauthorizedHandler(() => {
      this.auth = { ...this.auth, authenticated: false };
    });

    if (typeof window !== 'undefined') {
      const mql = window.matchMedia('(prefers-color-scheme: dark)');
      this.systemDark = mql.matches;
      mql.addEventListener('change', (e) => {
        this.systemDark = e.matches;
        this.applyColorSchemeDOM();
      });

      this.syncThemeFromStorage();
      window.addEventListener('storage', (e) => {
        if (e.key === 'color-scheme') {
          this.syncThemeFromStorage();
        }
      });
    }
  }

  get isDark(): boolean {
    if (this.themePref === 'dark') return true;
    if (this.themePref === 'light') return false;
    return this.systemDark;
  }

  private syncThemeFromStorage() {
    try {
      const stored = localStorage.getItem('color-scheme');
      if (stored === 'light' || stored === 'dark') {
        this.themePref = stored;
      } else {
        this.themePref = 'system';
      }
    } catch {
      this.themePref = 'system';
    }
    this.applyColorSchemeDOM();
  }

  setTheme(pref: ThemePref) {
    this.themePref = pref;
    try {
      if (pref === 'system') {
        localStorage.removeItem('color-scheme');
      } else {
        localStorage.setItem('color-scheme', pref);
      }
    } catch {
      // ignore storage failure
    }
    this.applyColorSchemeDOM();
  }

  // Two-state comfort toggle per modern-web-guidance: switches opposite of currently rendered scheme,
  // and removes storage override when returning to system preference.
  toggleThemeQuick() {
    const target: 'light' | 'dark' = this.isDark ? 'light' : 'dark';
    const matchesSystem = (target === 'dark') === this.systemDark;
    this.setTheme(matchesSystem ? 'system' : target);
  }

  private applyColorSchemeDOM() {
    if (typeof document === 'undefined') return;
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) {
      meta.setAttribute('content', this.themePref === 'system' ? 'light dark' : this.themePref);
    }
    document.documentElement.classList.toggle('dark', this.isDark);
  }

  notify(message: string, tone: ToastItem['tone'] = 'info') {
    const id = ++this.toastSeq;
    this.toasts = [...this.toasts, { id, message, tone }];
    setTimeout(() => {
      this.toasts = this.toasts.filter((t) => t.id !== id);
    }, 4200);
  }

  dismissToast(id: number) {
    this.toasts = this.toasts.filter((t) => t.id !== id);
  }

  bumpRevision() {
    this.dataRevision++;
  }

  async initAuth() {
    try {
      this.auth = await api.authStatus();
    } finally {
      this.authLoaded = true;
    }
    if (this.auth.authenticated) {
      await this.loadReferenceData();
    }
  }

  async loadReferenceData() {
    const [settingsRes, catsRes, tagsRes] = await Promise.all([
      api.getSettings(),
      api.listCategories(),
      api.listTags(),
    ]);
    this.settings = settingsRes;
    this.categories = catsRes.categories;
    this.tags = tagsRes.tags;
  }
}

export const app = new AppState();
