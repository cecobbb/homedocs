import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { formatISODateToDMY, parseUserDateInput } from '../src/lib/dates.ts';

describe('formatISODateToDMY', () => {
  it('formats valid ISO date to DD.MM.YYYY', () => {
    assert.equal(formatISODateToDMY('2032-01-20'), '20.01.2032');
    assert.equal(formatISODateToDMY('2028-08-01'), '01.08.2028');
  });

  it('returns empty string for blank or invalid inputs', () => {
    assert.equal(formatISODateToDMY(''), '');
    assert.equal(formatISODateToDMY(null), '');
    assert.equal(formatISODateToDMY(undefined), '');
    assert.equal(formatISODateToDMY('2026-02-31'), '');
  });
});

describe('parseUserDateInput', () => {
  it('parses DD.MM.YYYY and common delimiter variants', () => {
    assert.equal(parseUserDateInput('20.01.2032'), '2032-01-20');
    assert.equal(parseUserDateInput('1.8.2028'), '2028-08-01');
    assert.equal(parseUserDateInput('20/01/2032'), '2032-01-20');
    assert.equal(parseUserDateInput('20-01-2032'), '2032-01-20');
    assert.equal(parseUserDateInput('20,01,2032'), '2032-01-20');
  });

  it('parses ISO and YYYY-prefixed variants', () => {
    assert.equal(parseUserDateInput('2032-01-20'), '2032-01-20');
    assert.equal(parseUserDateInput('2032.01.20'), '2032-01-20');
  });

  it('parses compact 8-digit and 6-digit inputs', () => {
    assert.equal(parseUserDateInput('20012032'), '2032-01-20');
    assert.equal(parseUserDateInput('20320120'), '2032-01-20');
    assert.equal(parseUserDateInput('200132'), '2032-01-20');
    assert.equal(parseUserDateInput('150695'), '1995-06-15');
  });

  it('returns empty string for blank input', () => {
    assert.equal(parseUserDateInput(''), '');
    assert.equal(parseUserDateInput('   '), '');
  });

  it('rejects impossible calendar dates and incomplete strings', () => {
    assert.equal(parseUserDateInput('31.02.2026'), null);
    assert.equal(parseUserDateInput('29.02.2025'), null);
    assert.equal(parseUserDateInput('32.01.2026'), null);
    assert.equal(parseUserDateInput('abc'), null);
    assert.equal(parseUserDateInput('20.01'), null);
  });

  it('accepts valid leap day', () => {
    assert.equal(parseUserDateInput('29.02.2028'), '2028-02-29');
  });
});
