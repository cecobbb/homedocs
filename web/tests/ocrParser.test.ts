import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { parseOcrText } from '../src/lib/ocrParser.ts';

describe('parseOcrText', () => {
  it('parses TD3 Passport MRZ lines', () => {
    const text = [
      'PASSPORT',
      'P<BGRIVANOV<<IVAN<PETROV<<<<<<<<<<<<<<<<<<<<',
      '3849201948BGR8805142M3108205<<<<<<<<<<<<<<04',
    ].join('\n');

    const parsed = parseOcrText(text, '2026-12-10');
    assert.equal(parsed.suggestedType, 'document');
    assert.equal(parsed.title, 'Passport');
    assert.equal(parsed.issuer, 'BGR');
    assert.equal(parsed.docNumber, '384920194');
    assert.equal(parsed.expiresAt, '2031-08-20');
  });

  it('parses TD1 National ID MRZ lines', () => {
    const text = [
      'IDENTITY CARD',
      'IDBGR6482910345<<<<<<<<<<<<<<<',
      '8805142M2911038BGR<<<<<<<<<<<4',
      'IVANOV<<MARIA<<<<<<<<<<<<<<<<<',
    ].join('\n');

    const parsed = parseOcrText(text, '2026-12-10');
    assert.equal(parsed.suggestedType, 'document');
    assert.equal(parsed.title, 'National ID');
    assert.equal(parsed.issuer, 'BGR');
    assert.equal(parsed.docNumber, '648291034');
    assert.equal(parsed.expiresAt, '2029-11-03');
  });

  it('parses English warranty receipt and computes expiration date', () => {
    const text = [
      'Best Buy Electronics',
      'Purchase Date: 2026-06-15',
      'MacBook Pro 14 M4',
      'Serial No: C02XYZ987654',
      'Warranty: 24 months',
      'Total: $1,999.00'.replace(',', ''),
    ].join('\n');

    const parsed = parseOcrText(text, '2026-12-10');
    assert.equal(parsed.suggestedType, 'warranty');
    assert.equal(parsed.vendor, 'Best Buy Electronics');
    assert.equal(parsed.purchasedAt, '2026-06-15');
    assert.equal(parsed.warrantyMonths, 24);
    assert.equal(parsed.expiresAt, '2028-06-15');
    assert.equal(parsed.serialNumber, 'C02XYZ987654');
    assert.equal(parsed.price, '1999.00');
    assert.equal(parsed.currency, 'USD');
  });

  it('parses Bulgarian receipt with DD.MM.YYYY, Cyrillic warranty, and BGN price', () => {
    const text = [
      'Технополис България',
      'Касов бон',
      'Дата: 14.03.2026',
      'Гаранция: 24 месеца',
      'Сер. № SN-98234',
      'Общо: 499,00 лв.',
    ].join('\n');

    const parsed = parseOcrText(text, '2026-12-10');
    assert.equal(parsed.suggestedType, 'warranty');
    assert.equal(parsed.vendor, 'Технополис България');
    assert.equal(parsed.purchasedAt, '2026-03-14');
    assert.equal(parsed.warrantyMonths, 24);
    assert.equal(parsed.expiresAt, '2028-03-14');
    assert.equal(parsed.serialNumber, 'SN-98234');
    assert.equal(parsed.price, '499.00');
    assert.equal(parsed.currency, 'BGN');
  });

  it('parses insurance policy document with named month date and URL', () => {
    const text = [
      'Allianz Home Insurance',
      'Policy No: POL-88412',
      'Issue Date: 15 Nov 2025',
      'Valid until: 15 Nov 2027',
      'Renew online at https://portal.allianz.example/renew',
    ].join('\n');

    const parsed = parseOcrText(text, '2026-12-10');
    assert.equal(parsed.suggestedType, 'document');
    assert.equal(parsed.title, 'Insurance Policy');
    assert.equal(parsed.issuer, 'Allianz Home Insurance');
    assert.equal(parsed.docNumber, 'POL-88412');
    assert.equal(parsed.issuedAt, '2025-11-15');
    assert.equal(parsed.expiresAt, '2027-11-15');
    assert.equal(parsed.renewalUrl, 'https://portal.allianz.example/renew');
  });

  it('handles empty or noisy text safely', () => {
    const parsed = parseOcrText('   \n  ---  \n  ', '2026-12-10');
    assert.equal(parsed.expiresAt, undefined);
    assert.equal(parsed.docNumber, undefined);
    assert.deepEqual(parsed.filledFields, []);
  });
});
