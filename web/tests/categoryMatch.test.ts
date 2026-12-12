import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { suggestCategoryIconKey, suggestCategoryId } from '../src/lib/categoryMatch.ts';
import type { Category } from '../src/lib/types.ts';

const seededCategories: Category[] = [
  { id: 'cat_identity', name: 'Identity & IDs', itemType: 'document', color: '#0ea5e9', icon: 'id-card', createdAt: '' },
  { id: 'cat_insurance', name: 'Insurance', itemType: 'document', color: '#10b981', icon: 'shield-check', createdAt: '' },
  { id: 'cat_housing', name: 'Housing & Utilities', itemType: 'document', color: '#f59e0b', icon: 'home', createdAt: '' },
  { id: 'cat_vehicles', name: 'Vehicles', itemType: 'document', color: '#6366f1', icon: 'car', createdAt: '' },
  { id: 'cat_finance', name: 'Finance & Legal', itemType: 'document', color: '#14b8a6', icon: 'landmark', createdAt: '' },
  { id: 'cat_health', name: 'Health', itemType: 'document', color: '#ec4899', icon: 'heart-pulse', createdAt: '' },
  { id: 'cat_electronics', name: 'Electronics', itemType: 'warranty', color: '#3b82f6', icon: 'laptop', createdAt: '' },
  { id: 'cat_appliances', name: 'Appliances', itemType: 'warranty', color: '#8b5cf6', icon: 'refrigerator', createdAt: '' },
  { id: 'cat_furniture', name: 'Furniture & Home', itemType: 'warranty', color: '#d97706', icon: 'armchair', createdAt: '' },
  { id: 'cat_tools', name: 'Tools & Garden', itemType: 'warranty', color: '#65a30d', icon: 'wrench', createdAt: '' },
  { id: 'cat_other', name: 'Other', itemType: 'both', color: '#64748b', icon: 'folder', createdAt: '' },
];

describe('suggestCategoryIconKey', () => {
  it('matches passport and ID documents in EN and BG', () => {
    assert.equal(suggestCategoryIconKey('Passport'), 'id-card');
    assert.equal(suggestCategoryIconKey('Международен паспорт'), 'id-card');
    assert.equal(suggestCategoryIconKey('Лична карта'), 'id-card');
  });

  it('matches cards and banks to landmark and casco insurance to shield-check', () => {
    assert.equal(suggestCategoryIconKey('Obb debit card'), 'landmark');
    assert.equal(suggestCategoryIconKey('Каско кола'), 'shield-check');
  });

  it('returns null for unrecognized text', () => {
    assert.equal(suggestCategoryIconKey(''), null);
    assert.equal(suggestCategoryIconKey('Random Thing 123'), null);
  });
});

describe('suggestCategoryId', () => {
  it('picks seeded Identity & IDs for Passport documents', () => {
    assert.equal(suggestCategoryId('Passport', seededCategories, 'document'), 'cat_identity');
  });

  it('prefers direct custom category name match over generic icon fallback', () => {
    const customList: Category[] = [
      ...seededCategories,
      { id: 'cat_custom_passport', name: 'Passport', itemType: 'document', color: '#2563eb', icon: 'id-card', createdAt: '' },
    ];
    assert.equal(suggestCategoryId('Passport Ivan', customList, 'document'), 'cat_custom_passport');
  });

  it('does not pick a document-only category when itemType is warranty', () => {
    assert.equal(suggestCategoryId('Passport', seededCategories, 'warranty'), null);
  });
});
