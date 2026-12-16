import { describe, expect, it } from 'vitest';
import type { BrowserApi } from './browserApi';
import { clearExternalTtsConfig, loadExternalTtsRuntimeConfig, saveExternalTtsConfig, validateExternalTtsInput } from './ttsConfig';

function browserApiMock() {
  const localData: Record<string, unknown> = {};
  const syncData: Record<string, unknown> = {};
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
  const api = {
    storage: { local: area(localData), sync: area(syncData) },
    runtime: { async sendMessage() { return undefined; }, onMessage: { addListener() {} } },
    tabs: { async query() { return []; }, async sendMessage() { return undefined; } },
  } as BrowserApi;
  return { api, localData, syncData };
}

const validAzure = {
  providerKind: 'azure-speech',
  endpoint: '',
  region: 'brazilsouth',
  model: '',
  voice: 'pt-BR-FranciscaNeural',
  keyStorage: 'local',
  enabled: true,
  consented: true,
  apiKey: 'azure-key-test',
};

const validOpenAi = {
  providerKind: 'openai-speech',
  endpoint: 'https://tts.example.com/v1/audio/speech',
  region: '',
  model: 'tts-1',
  voice: 'pt-BR-FranciscaNeural',
  keyStorage: 'sync',
  enabled: true,
  consented: true,
  apiKey: 'proxy-key-test',
};

describe('external TTS configuration validation', () => {
  it('TTS-R02 TTS-R02a requires an HTTPS endpoint for OpenAI-compatible speech mode', () => {
    const insecure = validateExternalTtsInput({ ...validOpenAi, endpoint: 'http://tts.example.com' });
    expect(insecure.valid).toBe(false);
    expect(insecure.errors.endpoint).toBeTruthy();
    expect(validateExternalTtsInput(validOpenAi).valid).toBe(true);
  });

  it('TTS-R02b requires region and subscription key for official Azure Speech mode', () => {
    const missing = validateExternalTtsInput({ ...validAzure, region: '', apiKey: '' });
    expect(missing.errors.region).toBeTruthy();
    expect(missing.errors.apiKey).toBeTruthy();
    expect(validateExternalTtsInput(validAzure).valid).toBe(true);
  });

  it('TTS-R02a allows keyless OpenAI-compatible endpoints but still requires a voice', () => {
    const keyless = validateExternalTtsInput({ ...validOpenAi, apiKey: '' });
    expect(keyless.valid).toBe(true);
    const noVoice = validateExternalTtsInput({ ...validOpenAi, voice: '' });
    expect(noVoice.errors.voice).toBeTruthy();
  });

  it('TTS-R03 blocks enabled configuration without consent or explicit key storage', () => {
    const noConsent = validateExternalTtsInput({ ...validAzure, consented: false });
    expect(noConsent.valid).toBe(false);
    expect(noConsent.errors.consented).toBeTruthy();
    const noStorage = validateExternalTtsInput({ ...validAzure, keyStorage: null });
    expect(noStorage.errors.keyStorage).toBeTruthy();
  });

  it('TTS-R02c reports per-field errors instead of a single generic failure', () => {
    const result = validateExternalTtsInput({ providerKind: null, endpoint: '', region: '', model: '', voice: '', keyStorage: null, enabled: true, consented: false, apiKey: '' });
    expect(Object.keys(result.errors).length).toBeGreaterThanOrEqual(3);
  });
});

describe('external TTS key storage', () => {
  it('TTS-R03 stores the key only in the explicitly chosen area and never in metadata', async () => {
    const { api, localData, syncData } = browserApiMock();
    await saveExternalTtsConfig(api, validOpenAi);

    expect(syncData.externalTtsKey).toBe('proxy-key-test');
    expect(localData.externalTtsKey).toBeUndefined();
    expect(JSON.stringify(localData.externalTtsConfig)).not.toContain('proxy-key-test');
  });

  it('TTS-R03 loads runtime credentials inside extension code only', async () => {
    const { api } = browserApiMock();
    await saveExternalTtsConfig(api, validAzure);
    const runtime = await loadExternalTtsRuntimeConfig(api);
    expect(runtime?.apiKey).toBe('azure-key-test');
    expect(runtime?.region).toBe('brazilsouth');
  });

  it('TTS-R01 external TTS is absent by default and can be fully cleared', async () => {
    const { api } = browserApiMock();
    expect(await loadExternalTtsRuntimeConfig(api)).toBeNull();
    await saveExternalTtsConfig(api, validAzure);
    await clearExternalTtsConfig(api);
    expect(await loadExternalTtsRuntimeConfig(api)).toBeNull();
  });
});
