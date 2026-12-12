import type { Category, ItemType } from './types';

function escapeRegex(str: string): string {
  return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function exactWord(word: string): RegExp {
  return new RegExp(`(?<![\\p{L}\\p{N}])${escapeRegex(word)}(?![\\p{L}\\p{N}])`, 'iu');
}

type KeywordMatcher = string | RegExp;

const ICON_KEYWORD_GROUPS: Array<{ key: string; matchers: KeywordMatcher[] }> = [
  {
    key: 'id-card',
    matchers: [
      'passport',
      'паспорт',
      'id card',
      'national id',
      'identity',
      'лична карта',
      'driver',
      'driving',
      'license',
      'licence',
      'шофьор',
      'книжка',
      exactWord('visa'),
      exactWord('виза'),
      'residence',
      'permit',
    ],
  },
  {
    key: 'shield-check',
    matchers: ['insurance', 'застраховк', 'полиц', 'каско', 'casco', 'гражданска'],
  },
  {
    key: 'home',
    matchers: [
      'house',
      'home',
      'apartment',
      exactWord('rent'),
      'lease',
      'mortgage',
      'наем',
      'ипотек',
      'жилище',
      'апартамент',
      'нотариален',
      'utility',
      'utilities',
      exactWord('ток'),
      exactWord('вода'),
      exactWord('газ'),
    ],
  },
  {
    key: 'car',
    matchers: [
      exactWord('car'),
      'vehicle',
      exactWord('auto'),
      'кола',
      'автомобил',
      exactWord('гтп'),
      'винетк',
      'vignette',
      'талон',
      'мотор',
    ],
  },
  {
    key: 'landmark',
    matchers: [
      'bank',
      'debit',
      'credit',
      exactWord('card'),
      exactWord('obb'),
      exactWord('обб'),
      exactWord('дск'),
      exactWord('dsk'),
      'unicredit',
      'уникредит',
      'postbank',
      'пощенска',
      'revolut',
      'fibank',
      'finance',
      exactWord('tax'),
      'legal',
      'contract',
      'договор',
      'данък',
      exactWord('карта'),
      'банка',
      'кредит',
      'дебит',
    ],
  },
  {
    key: 'heart-pulse',
    matchers: [
      'health',
      'medical',
      'doctor',
      'dentist',
      'hospital',
      'здрав',
      'медицин',
      'лекар',
      'болниц',
      'ваксин',
      'vaccine',
    ],
  },
  {
    key: 'laptop',
    matchers: [
      'laptop',
      'macbook',
      'phone',
      'iphone',
      'samsung',
      'pixel',
      'ipad',
      'tablet',
      exactWord('tv'),
      'monitor',
      'camera',
      'headphones',
      'playstation',
      'xbox',
      'computer',
      'лаптоп',
      'телефон',
      'телевизор',
      'монитор',
      'компютър',
      'електроник',
    ],
  },
  {
    key: 'refrigerator',
    matchers: [
      'fridge',
      'refrigerator',
      'washer',
      'washing',
      'dryer',
      'dishwasher',
      'oven',
      'microwave',
      'vacuum',
      'air conditioner',
      'хладилник',
      'пералн',
      'сушилн',
      'миялн',
      'фурна',
      'климатик',
      'прахосмукач',
      'бойлер',
    ],
  },
  {
    key: 'armchair',
    matchers: [
      'sofa',
      'couch',
      'chair',
      'armchair',
      'table',
      'desk',
      exactWord('bed'),
      'mattress',
      'wardrobe',
      'furniture',
      'диван',
      'фотьойл',
      'маса',
      'стол',
      'легло',
      'матрак',
      'гардероб',
      'мебел',
    ],
  },
  {
    key: 'wrench',
    matchers: [
      'drill',
      exactWord('saw'),
      'mower',
      exactWord('tool'),
      'tools',
      'garden',
      'bosch',
      'makita',
      'dewalt',
      'инструмент',
      'бормашин',
      'косачк',
      'градин',
    ],
  },
];

function matchesAny(normalizedLower: string, raw: string, matchers: KeywordMatcher[]): boolean {
  return matchers.some((m) => (typeof m === 'string' ? normalizedLower.includes(m) : m.test(raw)));
}

/**
 * Matches free-form English or Bulgarian text (title, OCR text, or category name)
 * to one of the bundled category icon keys, or returns null when nothing matches.
 */
export function suggestCategoryIconKey(text: string): string | null {
  const trimmed = text.trim();
  const normalized = trimmed.toLowerCase();
  if (!normalized) return null;

  for (const group of ICON_KEYWORD_GROUPS) {
    if (matchesAny(normalized, trimmed, group.matchers)) {
      return group.key;
    }
  }
  return null;
}

/**
 * Picks the best compatible category ID for an item from its title/OCR text,
 * preferring direct custom category name matches before falling back to icon-key matching.
 */
export function suggestCategoryId(text: string, categories: Category[], itemType: ItemType): string | null {
  const trimmed = text.trim();
  const normalized = trimmed.toLowerCase();
  if (!normalized || categories.length === 0) return null;

  const compatible = categories.filter((c) => c.itemType === itemType || c.itemType === 'both');
  if (compatible.length === 0) return null;

  const directNameMatch = compatible.find((c) => {
    const name = c.name.trim().toLowerCase();
    return name.length >= 3 && normalized.includes(name);
  });
  if (directNameMatch) {
    return directNameMatch.id;
  }

  const iconKey = suggestCategoryIconKey(trimmed);
  if (!iconKey) return null;

  const iconMatch = compatible.find((c) => c.icon?.trim().toLowerCase() === iconKey);
  return iconMatch?.id ?? null;
}
