export function formatDate(iso?: string | null): string {
  if (!iso) return '—';
  const [y, m, d] = iso.split('-').map(Number);
  if (!y || !m || !d) return iso;
  const date = new Date(Date.UTC(y, m - 1, d));
  return new Intl.DateTimeFormat(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'UTC',
  }).format(date);
}

export function formatCountdown(days?: number): string {
  if (days === undefined || days === null) return 'Lifetime';
  if (days === 0) return 'Expires today';
  if (days < 0) {
    const ago = Math.abs(days);
    return `Expired ${ago}d ago`;
  }
  if (days < 60) {
    return `${days}d left`;
  }
  const years = Math.floor(days / 365);
  const remDays = days % 365;
  const months = Math.floor(remDays / 30);
  if (years > 0 && months > 0) return `${years}y ${months}m left`;
  if (years > 0) return `${years}y left`;
  const m = Math.floor(days / 30);
  const d = days % 30;
  return d > 0 ? `${m}m ${d}d left` : `${m}m left`;
}

export function addMonthsCalendar(isoDate: string, months: number): string {
  const parts = isoDate.split('-').map(Number);
  if (parts.length !== 3 || parts.some(Number.isNaN)) return '';
  const [y, m, d] = parts;
  const totalMonths = y * 12 + (m - 1) + months;
  const targetYear = Math.floor(totalMonths / 12);
  const targetMonth = (totalMonths % 12) + 1;
  const lastDay = new Date(Date.UTC(targetYear, targetMonth, 0)).getUTCDate();
  const clampedDay = Math.min(d, lastDay);
  const mm = String(targetMonth).padStart(2, '0');
  const dd = String(clampedDay).padStart(2, '0');
  return `${targetYear}-${mm}-${dd}`;
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function formatPrice(cents?: number, currency = 'USD'): string {
  if (cents === undefined || cents === null) return '—';
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency: currency || 'USD',
    }).format(cents / 100);
  } catch {
    return `${(cents / 100).toFixed(2)} ${currency}`;
  }
}

export function todayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

function buildValidISODate(y: number, m: number, d: number): string | null {
  if (!Number.isInteger(y) || !Number.isInteger(m) || !Number.isInteger(d)) return null;
  if (y < 1900 || y > 2199 || m < 1 || m > 12 || d < 1 || d > 31) return null;
  const dt = new Date(Date.UTC(y, m - 1, d));
  if (dt.getUTCFullYear() !== y || dt.getUTCMonth() !== m - 1 || dt.getUTCDate() !== d) {
    return null;
  }
  return `${String(y).padStart(4, '0')}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
}

function expandTwoDigitYear(yy: number): number {
  return yy >= 70 ? 1900 + yy : 2000 + yy;
}

export function formatISODateToDMY(iso?: string | null): string {
  if (!iso) return '';
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso.trim());
  if (!match) return '';
  const [, yyyy, mm, dd] = match;
  if (!buildValidISODate(Number(yyyy), Number(mm), Number(dd))) return '';
  return `${dd}.${mm}.${yyyy}`;
}

/**
 * Parses flexible user-typed dates (`DD.MM.YYYY`, `DD/MM/YYYY`, `YYYY-MM-DD`, `DDMMYYYY`, `DDMMYY`)
 * into canonical ISO `YYYY-MM-DD`. Returns `''` for blank input and `null` for invalid dates.
 */
export function parseUserDateInput(raw: string): string | null {
  const trimmed = raw.trim();
  if (trimmed === '') return '';

  // 1. YYYY-MM-DD / YYYY.MM.DD / YYYY/MM/DD / YYYY,MM,DD / YYYY MM DD
  let match = /^(\d{4})[.\-/,\s]+(\d{1,2})[.\-/,\s]+(\d{1,2})$/.exec(trimmed);
  if (match) {
    return buildValidISODate(Number(match[1]), Number(match[2]), Number(match[3]));
  }

  // 2. DD.MM.YYYY / DD/MM/YYYY / DD-MM-YYYY (also supports 2-digit YY)
  match = /^(\d{1,2})[.\-/,\s]+(\d{1,2})[.\-/,\s]+(\d{2}|\d{4})$/.exec(trimmed);
  if (match) {
    const d = Number(match[1]);
    const m = Number(match[2]);
    const rawYear = match[3];
    const y = rawYear.length === 2 ? expandTwoDigitYear(Number(rawYear)) : Number(rawYear);
    return buildValidISODate(y, m, d);
  }

  // 3. Compact 8 digits: try DDMMYYYY first, then YYYYMMDD
  match = /^(\d{8})$/.exec(trimmed);
  if (match) {
    const s = match[1];
    const d1 = Number(s.slice(0, 2));
    const m1 = Number(s.slice(2, 4));
    const y1 = Number(s.slice(4, 8));
    if (y1 >= 1900 && y1 <= 2199) {
      const asDMY = buildValidISODate(y1, m1, d1);
      if (asDMY) return asDMY;
    }
    const y2 = Number(s.slice(0, 4));
    const m2 = Number(s.slice(4, 6));
    const d2 = Number(s.slice(6, 8));
    if (y2 >= 1900 && y2 <= 2199) {
      return buildValidISODate(y2, m2, d2);
    }
    return null;
  }

  // 4. Compact 6 digits: DDMMYY
  match = /^(\d{6})$/.exec(trimmed);
  if (match) {
    const s = match[1];
    const d = Number(s.slice(0, 2));
    const m = Number(s.slice(2, 4));
    const y = expandTwoDigitYear(Number(s.slice(4, 6)));
    return buildValidISODate(y, m, d);
  }

  return null;
}
