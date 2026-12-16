import type { BrowserApi } from './browserApi';

export interface SitePreference {
  petEnabled: boolean;
  processingEnabled: boolean;
}

export type SitePreferences = Record<string, Partial<SitePreference>>;

export function normalizeSiteOrigin(url: string): string | null {
  try {
    const parsed = new URL(url);
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return null;
    }
    return parsed.origin;
  } catch {
    return null;
  }
}

export async function readSitePreferences(api: BrowserApi | null): Promise<SitePreferences> {
  if (!api) {
    return {};
  }
  const stored = await api.storage.local.get('sitePreferences');
  const value = stored.sitePreferences;
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? value as SitePreferences
    : {};
}

export function isProcessingEnabledForUrl(url: string, preferences: SitePreferences): boolean {
  const origin = normalizeSiteOrigin(url);
  return origin !== null && preferences[origin]?.processingEnabled !== false;
}

export function isPetEnabledForUrl(url: string, preferences: SitePreferences): boolean {
  const origin = normalizeSiteOrigin(url);
  return origin !== null && preferences[origin]?.petEnabled !== false;
}

// BRW-R15a
export async function saveSitePreference(
  api: BrowserApi,
  origin: string,
  patch: Partial<SitePreference>,
): Promise<void> {
  const preferences = await readSitePreferences(api);
  const current = preferences[origin] ?? {};
  await api.storage.local.set({
    sitePreferences: {
      ...preferences,
      [origin]: { ...current, ...patch },
    },
  });
}
