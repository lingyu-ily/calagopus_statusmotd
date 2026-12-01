import assert from 'node:assert/strict';
import test from 'node:test';
import { DEFAULT_STATUS, normalizeSettings, settingsSchema } from './schemas.ts';
import { strings } from './translations.ts';

const icon = { custom: false, sha256: 'abc', width: 64 as const, height: 64 as const };

test('normalizes UUID order, duplicate Eggs, and text', () => {
  const first = '10000000-0000-4000-8000-000000000000';
  const second = '20000000-0000-4000-8000-000000000000';
  const settings = normalizeSettings({
    monitoredEggUuids: [second, first, second], icon,
    ...structuredClone(DEFAULT_STATUS),
    offline: { ...DEFAULT_STATUS.offline, motd: '  &cOffline  ' },
  });
  assert.deepEqual(settings.monitoredEggUuids, [first, second]);
  assert.equal(settings.offline.motd, '&cOffline');
});

test('rejects invalid lengths and exposes both languages', () => {
  const result = settingsSchema.safeParse({ monitoredEggUuids: [], icon, ...structuredClone(DEFAULT_STATUS), offline: { ...DEFAULT_STATUS.offline, motd: 'x'.repeat(513) } });
  assert.equal(result.success, false);
  assert.equal(strings('en').save, 'Save settings');
  assert.equal(strings('zh-TW').save, '儲存設定');
});
