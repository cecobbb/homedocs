import armchair1x from '../assets/category-icons/armchair-1x.webp?no-inline';
import armchair2x from '../assets/category-icons/armchair-2x.webp?no-inline';
import car1x from '../assets/category-icons/car-1x.webp?no-inline';
import car2x from '../assets/category-icons/car-2x.webp?no-inline';
import folder1x from '../assets/category-icons/folder-1x.webp?no-inline';
import folder2x from '../assets/category-icons/folder-2x.webp?no-inline';
import heartPulse1x from '../assets/category-icons/heart-pulse-1x.webp?no-inline';
import heartPulse2x from '../assets/category-icons/heart-pulse-2x.webp?no-inline';
import home1x from '../assets/category-icons/home-1x.webp?no-inline';
import home2x from '../assets/category-icons/home-2x.webp?no-inline';
import idCard1x from '../assets/category-icons/id-card-1x.webp?no-inline';
import idCard2x from '../assets/category-icons/id-card-2x.webp?no-inline';
import landmark1x from '../assets/category-icons/landmark-1x.webp?no-inline';
import landmark2x from '../assets/category-icons/landmark-2x.webp?no-inline';
import laptop1x from '../assets/category-icons/laptop-1x.webp?no-inline';
import laptop2x from '../assets/category-icons/laptop-2x.webp?no-inline';
import refrigerator1x from '../assets/category-icons/refrigerator-1x.webp?no-inline';
import refrigerator2x from '../assets/category-icons/refrigerator-2x.webp?no-inline';
import shieldCheck1x from '../assets/category-icons/shield-check-1x.webp?no-inline';
import shieldCheck2x from '../assets/category-icons/shield-check-2x.webp?no-inline';
import wrench1x from '../assets/category-icons/wrench-1x.webp?no-inline';
import wrench2x from '../assets/category-icons/wrench-2x.webp?no-inline';
import type { Category } from './types';

export interface CategoryIconOption {
  key: string;
  label: string;
  src1x: string;
  src2x: string;
}

export const CATEGORY_ICON_LIST: CategoryIconOption[] = [
  { key: 'id-card', label: 'Identity & IDs', src1x: idCard1x, src2x: idCard2x },
  { key: 'shield-check', label: 'Insurance', src1x: shieldCheck1x, src2x: shieldCheck2x },
  { key: 'home', label: 'Housing & Home', src1x: home1x, src2x: home2x },
  { key: 'car', label: 'Vehicles', src1x: car1x, src2x: car2x },
  { key: 'landmark', label: 'Finance & Legal', src1x: landmark1x, src2x: landmark2x },
  { key: 'heart-pulse', label: 'Health', src1x: heartPulse1x, src2x: heartPulse2x },
  { key: 'laptop', label: 'Electronics', src1x: laptop1x, src2x: laptop2x },
  { key: 'refrigerator', label: 'Appliances', src1x: refrigerator1x, src2x: refrigerator2x },
  { key: 'armchair', label: 'Furniture', src1x: armchair1x, src2x: armchair2x },
  { key: 'wrench', label: 'Tools & Garden', src1x: wrench1x, src2x: wrench2x },
  { key: 'folder', label: 'Folder / Other', src1x: folder1x, src2x: folder2x },
];

export const CATEGORY_ICON_MAP: Record<string, CategoryIconOption> = Object.fromEntries(
  CATEGORY_ICON_LIST.map((item) => [item.key, item]),
);

/**
 * Resolves the category icon entry for a given Category, falling back to 'folder'
 * if an unrecognized icon key is stored, or returning null when uncategorized.
 */
export function resolveCategoryIcon(category?: Category | null): CategoryIconOption | null {
  if (!category) return null;
  const key = category.icon?.trim().toLowerCase();
  if (key && CATEGORY_ICON_MAP[key]) {
    return CATEGORY_ICON_MAP[key];
  }
  return CATEGORY_ICON_MAP['folder'];
}
