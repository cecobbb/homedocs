export interface ParsedScanResult {
  suggestedType?: 'document' | 'warranty';
  title?: string;
  expiresAt?: string;
  issuedAt?: string;
  purchasedAt?: string;
  warrantyMonths?: number;
  issuer?: string;
  docNumber?: string;
  brand?: string;
  serialNumber?: string;
  vendor?: string;
  price?: string;
  currency?: string;
  renewalUrl?: string;
  rawText: string;
  filledFields: string[];
}

interface DateMatch {
  iso: string;
  lineIdx: number;
  context: string;
}

const MONTH_MAP: Record<string, number> = {
  jan: 1,
  january: 1,
  feb: 2,
  february: 2,
  mar: 3,
  march: 3,
  apr: 4,
  april: 4,
  may: 5,
  jun: 6,
  june: 6,
  jul: 7,
  july: 7,
  aug: 8,
  august: 8,
  sep: 9,
  sept: 9,
  september: 9,
  oct: 10,
  october: 10,
  nov: 11,
  november: 11,
  dec: 12,
  december: 12,
  // Bulgarian abbreviations & names
  яну: 1,
  януари: 1,
  фев: 2,
  февруари: 2,
  мар: 3,
  март: 3,
  апр: 4,
  април: 4,
  май: 5,
  юни: 6,
  юли: 7,
  авг: 8,
  август: 8,
  сеп: 9,
  септември: 9,
  окт: 10,
  октомври: 10,
  ное: 11,
  ноември: 11,
  дек: 12,
  декември: 12,
};

function currentTodayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

function isValidYMD(year: number, month: number, day: number): boolean {
  if (year < 1950 || year > 2099 || month < 1 || month > 12 || day < 1 || day > 31) {
    return false;
  }
  const dt = new Date(Date.UTC(year, month - 1, day));
  return (
    dt.getUTCFullYear() === year &&
    dt.getUTCMonth() === month - 1 &&
    dt.getUTCDate() === day
  );
}

function toISO(year: number, month: number, day: number): string | null {
  if (!isValidYMD(year, month, day)) return null;
  return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

function addMonthsISO(isoDate: string, months: number): string | undefined {
  const parts = isoDate.split('-').map(Number);
  if (parts.length !== 3 || parts.some(Number.isNaN)) return undefined;
  const [y, m, d] = parts;
  const totalMonths = y * 12 + (m - 1) + months;
  const targetYear = Math.floor(totalMonths / 12);
  const targetMonth = (totalMonths % 12) + 1;
  const lastDay = new Date(Date.UTC(targetYear, targetMonth, 0)).getUTCDate();
  const clampedDay = Math.min(d, lastDay);
  return `${targetYear}-${String(targetMonth).padStart(2, '0')}-${String(clampedDay).padStart(2, '0')}`;
}

function parseMrzYYMMDD(yymmdd: string, refYear: number): string | undefined {
  if (!/^\d{6}$/.test(yymmdd)) return undefined;
  const yy = parseInt(yymmdd.slice(0, 2), 10);
  const mm = parseInt(yymmdd.slice(2, 4), 10);
  const dd = parseInt(yymmdd.slice(4, 6), 10);
  const year = 2000 + yy <= refYear + 30 ? 2000 + yy : 1900 + yy;
  return toISO(year, mm, dd) ?? undefined;
}

function parseMRZ(lines: string[], refYear: number): Partial<ParsedScanResult> | null {
  const mrzLines = lines
    .map((l) => l.replace(/\s+/g, '').toUpperCase())
    .filter((l) => /^[A-Z0-9<]{28,46}$/.test(l) && (l.includes('<<') || /^[PI][A-Z0-9<]/.test(l)));

  if (mrzLines.length < 2) return null;

  // TD3 Passport: 2 lines of ~44 chars
  for (let i = 0; i < mrzLines.length - 1; i++) {
    const l1 = mrzLines[i];
    const l2 = mrzLines[i + 1];
    if (l1.startsWith('P') && l1.length >= 40 && l2.length >= 28) {
      const issuer = l1.slice(2, 5).replace(/</g, '');
      const docNumber = l2.slice(0, 9).replace(/</g, '');
      const expRaw = l2.slice(21, 27);
      const expiresAt = parseMrzYYMMDD(expRaw, refYear);
      if (docNumber || expiresAt) {
        return {
          suggestedType: 'document',
          title: 'Passport',
          issuer: issuer || undefined,
          docNumber: docNumber || undefined,
          expiresAt,
        };
      }
    }
  }

  // TD1 National ID: 3 lines of ~30 chars
  for (let i = 0; i < mrzLines.length - 2; i++) {
    const l1 = mrzLines[i];
    const l2 = mrzLines[i + 1];
    if (/^(I|ID|AC)/.test(l1) && l1.length >= 28 && l1.length <= 34 && l2.length >= 28) {
      const issuer = l1.slice(2, 5).replace(/</g, '');
      const docNumber = l1.slice(5, 14).replace(/</g, '');
      const expRaw = l2.slice(8, 14);
      const expiresAt = parseMrzYYMMDD(expRaw, refYear);
      if (docNumber || expiresAt) {
        return {
          suggestedType: 'document',
          title: 'National ID',
          issuer: issuer || undefined,
          docNumber: docNumber || undefined,
          expiresAt,
        };
      }
    }
  }

  // TD2 ID/Visa: 2 lines of ~36 chars
  for (let i = 0; i < mrzLines.length - 1; i++) {
    const l1 = mrzLines[i];
    const l2 = mrzLines[i + 1];
    if (/^(I|ID|V)/.test(l1) && l1.length >= 34 && l1.length <= 39 && l2.length >= 28) {
      const issuer = l1.slice(2, 5).replace(/</g, '');
      const docNumber = l2.slice(0, 9).replace(/</g, '');
      const expRaw = l2.slice(21, 27);
      const expiresAt = parseMrzYYMMDD(expRaw, refYear);
      if (docNumber || expiresAt) {
        return {
          suggestedType: 'document',
          title: l1.startsWith('V') ? 'Visa' : 'National ID',
          issuer: issuer || undefined,
          docNumber: docNumber || undefined,
          expiresAt,
        };
      }
    }
  }

  return null;
}

function extractDates(lines: string[]): DateMatch[] {
  const matches: DateMatch[] = [];
  const seen = new Set<string>();

  const pushMatch = (iso: string | null, lineIdx: number) => {
    if (!iso) return;
    const key = `${lineIdx}:${iso}`;
    if (seen.has(key)) return;
    seen.add(key);
    const prev = lineIdx > 0 && lines[lineIdx - 1].length <= 36 ? lines[lineIdx - 1] : '';
    matches.push({
      iso,
      lineIdx,
      context: `${prev} ${lines[lineIdx]}`.toLowerCase(),
    });
  };

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];

    // YYYY-MM-DD or YYYY/MM/DD or YYYY.MM.DD
    for (const m of line.matchAll(/\b((?:19|20)\d{2})[./-](\d{1,2})[./-](\d{1,2})\b/g)) {
      pushMatch(toISO(Number(m[1]), Number(m[2]), Number(m[3])), i);
    }

    // DD.MM.YYYY, DD/MM/YYYY, DD-MM-YYYY (or MM/DD/YYYY when second part > 12)
    for (const m of line.matchAll(/\b(\d{1,2})[./-](\d{1,2})[./-]((?:19|20)\d{2})\b/g)) {
      const p1 = Number(m[1]);
      const p2 = Number(m[2]);
      const y = Number(m[3]);
      if (p2 > 12 && p1 <= 12) {
        pushMatch(toISO(y, p1, p2), i);
      } else {
        pushMatch(toISO(y, p2, p1), i);
      }
    }

    // DD Mon YYYY (English & Bulgarian)
    for (const m of line.matchAll(
      /\b(\d{1,2})\s+([A-Za-zА-Яа-я]{3,12})\.?\s*,?\s*((?:19|20)\d{2})\b/gu,
    )) {
      const month = MONTH_MAP[m[2].toLowerCase()];
      if (month) {
        pushMatch(toISO(Number(m[3]), month, Number(m[1])), i);
      }
    }

    // Mon DD, YYYY
    for (const m of line.matchAll(
      /\b([A-Za-zА-Яа-я]{3,12})\.?\s+(\d{1,2})\s*,?\s*((?:19|20)\d{2})\b/gu,
    )) {
      const month = MONTH_MAP[m[1].toLowerCase()];
      if (month) {
        pushMatch(toISO(Number(m[3]), month, Number(m[2])), i);
      }
    }
  }

  return matches;
}

function classifyType(text: string): 'document' | 'warranty' | undefined {
  const lower = text.toLowerCase();
  const warrantyPatterns = [
    /\bwarranty\b/,
    /\bguarantee\b/,
    /\breceipt\b/,
    /\binvoice\b/,
    /\bsubtotal\b/,
    /\bvat\b/,
    /\bs\/n\b/,
    /\bimei\b/,
    /\bserial\b/,
    /гаранция/,
    /касов\s*бон/,
    /фактура/,
    /общо/,
    /ддс/,
  ];
  const documentPatterns = [
    /\bpassport\b/,
    /\bdriver(?:'s)?\s*licen[cs]e\b/,
    /\binsurance\b/,
    /\bpolicy\b/,
    /\bidentity\b/,
    /\bid\s*card\b/,
    /\bresidence\b/,
    /\bpermit\b/,
    /\bvisa\b/,
    /\bcontract\b/,
    /\bcertificate\b/,
    /паспорт/,
    /лична\s*карта/,
    /застраховка/,
    /полица/,
    /договор/,
  ];

  const warrantyScore = warrantyPatterns.filter((re) => re.test(lower)).length;
  const documentScore = documentPatterns.filter((re) => re.test(lower)).length;

  if (warrantyScore > documentScore && warrantyScore >= 1) return 'warranty';
  if (documentScore > warrantyScore && documentScore >= 1) return 'document';
  return undefined;
}

function extractWarrantyMonths(text: string): number | undefined {
  const lines = text.split(/\r?\n/);

  for (const line of lines) {
    const yearMatch = line.match(
      /(?:warranty|guarantee|coverage|valid|term|гаранция|срок)?[^\d\n]{0,20}(\d{1,2})\s*-?\s*(?:years?|yrs?|yr|години|год\.?|г\.)\b/i,
    );
    if (yearMatch) {
      const yrs = parseInt(yearMatch[1], 10);
      if (yrs >= 1 && yrs <= 50) {
        return Math.min(600, yrs * 12);
      }
    }

    const monthMatch = line.match(
      /(?:warranty|guarantee|coverage|valid|term|гаранция|срок)[^\d\n]{0,24}(\d{1,3})\s*-?\s*(?:months?|mos?|mo|m\b|месеца|мес\.?|м\.)/i,
    );
    if (monthMatch) {
      const mos = parseInt(monthMatch[1], 10);
      if (mos >= 1 && mos <= 600) {
        return mos;
      }
    }
  }

  // Fallback standalone "24 months" / "24 месеца"
  const standaloneMonth = text.match(/\b(\d{1,3})\s*-?\s*(?:months?|месеца)\b/i);
  if (standaloneMonth) {
    const mos = parseInt(standaloneMonth[1], 10);
    if (mos >= 1 && mos <= 600) return mos;
  }

  return undefined;
}

function normalizeCurrency(raw: string | undefined): string | undefined {
  if (!raw) return undefined;
  const s = raw.trim().toUpperCase();
  if (s === '€' || s === 'EUR') return 'EUR';
  if (s === '$' || s === 'USD') return 'USD';
  if (s === '£' || s === 'GBP') return 'GBP';
  if (s === 'ЛВ' || s === 'ЛВ.' || s === 'BGN') return 'BGN';
  return undefined;
}

function extractPrice(lines: string[]): { price?: string; currency?: string } {
  const totalKeywordRe = /\b(?:grand\s*total|total|amount\s*(?:paid|due)?|paid|sum|общо|сума|всичко)\b/i;
  const amountWithCurrBefore = /([€$£]|EUR|USD|GBP|BGN)\s*(\d{1,6}(?:[.,]\d{2}))\b/i;
  const amountWithCurrAfter = /\b(\d{1,6}(?:[.,]\d{2}))\s*(€|\$|£|EUR|USD|GBP|BGN|лв\.?)/i;
  const bareAmount = /\b(\d{1,6}(?:[.,]\d{2}))\b/;

  // 1. Prefer lines with a total keyword
  for (let i = lines.length - 1; i >= 0; i--) {
    const line = lines[i];
    if (!totalKeywordRe.test(line)) continue;

    const mAfter = line.match(amountWithCurrAfter);
    if (mAfter) {
      return {
        price: mAfter[1].replace(',', '.'),
        currency: normalizeCurrency(mAfter[2]),
      };
    }
    const mBefore = line.match(amountWithCurrBefore);
    if (mBefore) {
      return {
        price: mBefore[2].replace(',', '.'),
        currency: normalizeCurrency(mBefore[1]),
      };
    }
    const mBare = line.match(bareAmount);
    if (mBare) {
      return { price: mBare[1].replace(',', '.') };
    }
  }

  // 2. Fallback: largest currency-tagged amount in the document
  let bestVal = -1;
  let bestPrice: string | undefined;
  let bestCurrency: string | undefined;

  for (const line of lines) {
    for (const m of line.matchAll(
      /([€$£]|EUR|USD|GBP|BGN)\s*(\d{1,6}(?:[.,]\d{2}))|\b(\d{1,6}(?:[.,]\d{2}))\s*(€|\$|£|EUR|USD|GBP|BGN|лв\.?)/gi,
    )) {
      const rawNum = (m[2] ?? m[3]).replace(',', '.');
      const rawCurr = m[1] ?? m[4];
      const val = Number.parseFloat(rawNum);
      if (!Number.isNaN(val) && val > bestVal) {
        bestVal = val;
        bestPrice = rawNum;
        bestCurrency = normalizeCurrency(rawCurr);
      }
    }
  }

  return { price: bestPrice, currency: bestCurrency };
}

function inferTitle(
  lines: string[],
  suggestedType: 'document' | 'warranty' | undefined,
  text: string,
): { title?: string; headerLine?: string } {
  const headerCandidate = lines.find((line) => {
    if (line.length < 3 || line.length > 60) return false;
    if (/^\d[\d\s./:-]*$/.test(line)) return false;
    if (/^[A-Z0-9<]{25,}$/.test(line.replace(/\s+/g, ''))) return false;
    if (/https?:\/\//i.test(line)) return false;
    return /[A-Za-zА-Яа-я]{2,}/u.test(line);
  });

  const lower = text.toLowerCase();
  if (/\bpassport\b|паспорт/i.test(lower)) return { title: 'Passport', headerLine: headerCandidate };
  if (/\bdriver(?:'s)?\s*licen[cs]e\b|шофьорска\s*книжка/i.test(lower)) {
    return { title: "Driver's License", headerLine: headerCandidate };
  }
  if (/\binsurance\b|\bpolicy\b|застраховка|полица/i.test(lower)) {
    return { title: 'Insurance Policy', headerLine: headerCandidate };
  }
  if (/\bidentity\b|\bid\s*card\b|лична\s*карта/i.test(lower)) {
    return { title: 'National ID', headerLine: headerCandidate };
  }
  if (suggestedType === 'warranty' && headerCandidate) {
    return { title: `${headerCandidate} Warranty`, headerLine: headerCandidate };
  }

  return { title: headerCandidate, headerLine: headerCandidate };
}

export function parseOcrText(rawText: string, today = currentTodayISO()): ParsedScanResult {
  const lines = rawText
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean);

  const result: ParsedScanResult = {
    rawText,
    filledFields: [],
  };

  if (lines.length === 0) {
    return result;
  }

  const refYear = parseInt(today.slice(0, 4), 10) || new Date().getFullYear();

  // 1. Check for ICAO MRZ first
  const mrz = parseMRZ(lines, refYear);
  if (mrz) {
    Object.assign(result, mrz);
  }

  // 2. Classify type if not already set by MRZ
  if (!result.suggestedType) {
    result.suggestedType = classifyType(rawText);
  }

  // 3. Extract & classify dates
  const dates = extractDates(lines);
  const expiryRe =
    /(?:expir|exp\b|valid\s*(?:until|thru|through|to)|good\s*thru|end\s*date|renewal|валидн?[ао]?\s*до|срок\s*до|до\s*дата)/i;
  const issueRe = /(?:issued|issue\s*date|date\s*of\s*issue|valid\s*from|издаден|дата\s*на\s*издаване)/i;
  const purchaseRe =
    /(?:purchase|bought|receipt|invoice|order\s*date|sale\s*date|касов\s*бон|фактура|\bдата\b)/i;

  for (const d of dates) {
    if (!result.expiresAt && expiryRe.test(d.context)) {
      result.expiresAt = d.iso;
    } else if (!result.issuedAt && issueRe.test(d.context)) {
      result.issuedAt = d.iso;
    } else if (!result.purchasedAt && purchaseRe.test(d.context)) {
      result.purchasedAt = d.iso;
    }
  }

  // Unlabeled date fallbacks
  if (!result.expiresAt && dates.length > 0) {
    const futureDates = dates.map((d) => d.iso).filter((iso) => iso > today).sort();
    if (futureDates.length > 0) {
      result.expiresAt = futureDates[futureDates.length - 1];
    }
  }

  const pastOrTodayDates = dates
    .map((d) => d.iso)
    .filter((iso) => iso <= today && iso !== result.expiresAt)
    .sort();

  if (pastOrTodayDates.length > 0) {
    const latestPast = pastOrTodayDates[pastOrTodayDates.length - 1];
    if (result.suggestedType === 'warranty') {
      if (!result.purchasedAt) result.purchasedAt = latestPast;
    } else if (result.suggestedType === 'document') {
      if (!result.issuedAt) result.issuedAt = latestPast;
    } else if (!result.purchasedAt && !result.issuedAt) {
      result.purchasedAt = latestPast;
    }
  }

  // 4. Warranty duration & auto-computed expiry
  const warrantyMonths = extractWarrantyMonths(rawText);
  if (warrantyMonths) {
    result.warrantyMonths = warrantyMonths;
    if (!result.suggestedType) result.suggestedType = 'warranty';
    if (!result.expiresAt) {
      result.expiresAt = addMonthsISO(result.purchasedAt || today, warrantyMonths);
    }
  }

  // 5. Price & Currency
  const { price, currency } = extractPrice(lines);
  if (price && (result.suggestedType === 'warranty' || currency)) {
    result.price = price;
    if (currency) result.currency = currency;
  } else if (currency) {
    result.currency = currency;
  }

  // 6. Identifiers & URL
  const serialMatch = rawText.match(
    /(?:serial(?:\s*(?:no\.?|num\.?|number|#))?|s\/n|imei|сер\.?\s*№|сериен\s*номер)\s*[:#-]?\s*([A-Z0-9][A-Z0-9-]{3,29})/i,
  );
  if (serialMatch) {
    result.serialNumber = serialMatch[1].trim();
  }

  if (!result.docNumber) {
    const docMatch = rawText.match(
      /(?:policy|document|passport|licen[cs]e|contract|cert(?:ificate)?)\s*(?:no\.?|num\.?|number|#|№)\s*[:#-]?\s*([A-Z0-9][A-Z0-9/-]{3,29})/i,
    );
    if (docMatch) {
      result.docNumber = docMatch[1].trim();
    }
  }

  const urlMatch = rawText.match(/https?:\/\/[^\s<>")]+/i);
  if (urlMatch) {
    result.renewalUrl = urlMatch[0].replace(/[.,;]+$/, '');
  }

  // 7. Title & Vendor / Issuer inference
  const { title, headerLine } = inferTitle(lines, result.suggestedType, rawText);
  if (!result.title && title) {
    result.title = title;
  }
  if (result.suggestedType === 'warranty' && !result.vendor && headerLine) {
    result.vendor = headerLine;
  }
  if (result.suggestedType === 'document' && !result.issuer && headerLine && headerLine !== result.title) {
    result.issuer = headerLine;
  }

  // 8. Build filledFields summary
  const fieldLabels: Array<[keyof ParsedScanResult, string]> = [
    ['title', 'Title'],
    ['expiresAt', 'Expiration Date'],
    ['issuedAt', 'Issue Date'],
    ['purchasedAt', 'Purchase Date'],
    ['warrantyMonths', 'Warranty Duration'],
    ['issuer', 'Issuer'],
    ['docNumber', 'Document #'],
    ['vendor', 'Store / Vendor'],
    ['serialNumber', 'Serial #'],
    ['price', 'Price'],
    ['renewalUrl', 'Renewal URL'],
  ];

  for (const [key, label] of fieldLabels) {
    if (result[key] !== undefined && result[key] !== '') {
      result.filledFields.push(label);
    }
  }

  return result;
}
