import { describe, expect, it } from 'vitest';
import type { BrowserApi } from './browserApi';
import { loadAiProviderConfig, loadAiRuntimeConfig, saveAiProviderConfig, validateAiConfigInput } from './aiConfig';

function browserApiMock() {
  const localData: Record<string, unknown> = {};
  const syncData: Record<string, unknown> = {};
  const area = (data: Record<string, unknown>) => ({
    async get(keys?: string | string[] | Record<string, unknown> | null) {
      if (typeof keys === 'string') {
        return { [keys]: data[keys] };
      }
      return { ...data };
    },
    async set(items: Record<string, unknown>) {
      Object.assign(data, items);
    },
    async remove(keys: string | string[]) {
      for (const key of Array.isArray(keys) ? keys : [keys]) {
        delete data[key];
      }
    },
  });
  const api = {
    storage: { local: area(localData), sync: area(syncData) },
    runtime: {
      async sendMessage() { return undefined; },
      onMessage: { addListener() {} },
    },
    tabs: {
      async query() { return []; },
      async sendMessage() { return undefined; },
    },
  } as BrowserApi;
  return { api, localData, syncData };
}

const validInput = {
  provider: 'openai',
  model: 'gpt-4o-mini',
  endpoint: '',
  keyStorage: 'local',
  enabled: true,
  privacyAcknowledged: true,
  apiKey: 'test-key-value',
};

describe('AI configuration', () => {
  it('BRW-R15b rejects missing provider model storage key endpoint or privacy acknowledgement with field errors', () => {
    const result = validateAiConfigInput({
      provider: 'invalid',
      model: '',
      endpoint: 'http://insecure.example.com',
      keyStorage: null,
      enabled: true,
      privacyAcknowledged: false,
      apiKey: '',
    });

    expect(result.valid).toBe(false);
    expect(result.errors.provider).toBeTruthy();
    expect(result.errors.model).toBeTruthy();
    expect(result.errors.keyStorage).toBeTruthy();
    expect(result.errors.apiKey).toBeTruthy();
    expect(result.errors.privacyAcknowledged).toBeTruthy();
  });

  it('BRW-R15b requires HTTPS for a custom OpenAI-compatible endpoint', () => {
    const insecure = validateAiConfigInput({ ...validInput, provider: 'custom', endpoint: 'http://llm.example.com/v1/chat/completions' });
    const secure = validateAiConfigInput({ ...validInput, provider: 'custom', endpoint: 'https://llm.example.com/v1/chat/completions' });

    expect(insecure.errors.endpoint).toBeTruthy();
    expect(secure.valid).toBe(true);
  });

  it('BRW-R12 stores keys only in the explicitly selected browser storage area', async () => {
    const { api, localData, syncData } = browserApiMock();

    const result = await saveAiProviderConfig(api, validInput);

    expect(result.valid).toBe(true);
    expect(localData.aiProviderKey).toBe('test-key-value');
    expect(syncData.aiProviderKey).toBeUndefined();
    expect(JSON.stringify(localData.aiProviderConfig)).not.toContain('test-key-value');
  });

  it('BRW-R12 moves the key when the user explicitly changes from local to sync storage', async () => {
    const { api, localData, syncData } = browserApiMock();
    await saveAiProviderConfig(api, validInput);
    await saveAiProviderConfig(api, { ...validInput, keyStorage: 'sync', apiKey: 'new-key' });

    expect(localData.aiProviderKey).toBeUndefined();
    expect(syncData.aiProviderKey).toBe('new-key');
  });

  it('BRW-R12 loads runtime credentials only inside extension code and never writes them to metadata', async () => {
    const { api } = browserApiMock();
    await saveAiProviderConfig(api, validInput);

    const metadata = await loadAiProviderConfig(api);
    const runtime = await loadAiRuntimeConfig(api);

    expect(metadata.hasKey).toBe(true);
    expect(runtime?.apiKey).toBe('test-key-value');
    expect(JSON.stringify(metadata.config)).not.toContain('test-key-value');
  });
});
