import { describe, expect, it } from 'vitest';
import type { BrowserApi } from './browserApi';
import { isPetEnabledForUrl, isProcessingEnabledForUrl, normalizeSiteOrigin, readSitePreferences, saveSitePreference } from './sitePrefs';

function browserApiMock() {
  const localData: Record<string, unknown> = {};
  const area = (data: Record<string, unknown>) => ({
    async get(keys?: string | string[] | Record<string, unknown> | null) {
      if (typeof keys === 'string') return { [keys]: data[keys] };
      return { ...data };
    },
    async set(items: Record<string, unknown>) { Object.assign(data, items); },
    async remove(keys: string | string[]) {
      for (const key of Array.isArray(keys) ? keys : [keys]) delete data[key];
    },
  });
  return {
    localData,
    api: {
      storage: { local: area(localData), sync: area({}) },
      runtime: { async sendMessage() { return undefined; }, onMessage: { addListener() {} } },
      tabs: { async query() { return []; }, async sendMessage() { return undefined; } },
    } as BrowserApi,
  };
}

describe('site preferences', () => {
  it('BRW-R04 normalizes only http and https origins', () => {
    expect(normalizeSiteOrigin('https://example.com/path')).toBe('https://example.com');
    expect(normalizeSiteOrigin('chrome://extensions')).toBeNull();
    expect(normalizeSiteOrigin('file:///tmp/a')).toBeNull();
  });

  it('BRW-R04 pet and processing are enabled by default and disabled per origin', async () => {
    const { api } = browserApiMock();
    await saveSitePreference(api, 'https://example.com', { processingEnabled: false });
    await saveSitePreference(api, 'https://other.com', { petEnabled: false });

    const preferences = await readSitePreferences(api);
    expect(isProcessingEnabledForUrl('https://example.com/a', preferences)).toBe(false);
    expect(isPetEnabledForUrl('https://example.com/a', preferences)).toBe(true);
    expect(isPetEnabledForUrl('https://other.com/b', preferences)).toBe(false);
    expect(isProcessingEnabledForUrl('https://unknown.com/c', preferences)).toBe(true);
  });

  it('BRW-R15a merging a preference patch preserves the other origin flags', async () => {
    const { api } = browserApiMock();
    await saveSitePreference(api, 'https://example.com', { petEnabled: false });
    await saveSitePreference(api, 'https://example.com', { processingEnabled: false });

    const preferences = await readSitePreferences(api);
    expect(preferences['https://example.com']).toEqual({ petEnabled: false, processingEnabled: false });
  });
});
