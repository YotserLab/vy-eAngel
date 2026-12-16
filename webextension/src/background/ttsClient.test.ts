import { describe, expect, it, vi } from 'vitest';
import type { BrowserApi } from '../lib/browserApi';
import type { ExternalTtsRuntimeConfig } from '../lib/ttsConfig';
import { maximumNarrationCharacters, publicTtsError, requestExternalTtsAudio, speakExternalTts, testExternalTtsConnection, type TtsFetchLike } from './ttsClient';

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

const azureConfig: ExternalTtsRuntimeConfig = {
  providerKind: 'azure-speech',
  endpoint: '',
  region: 'brazilsouth',
  model: '',
  voice: 'pt-BR-FranciscaNeural',
  keyStorage: 'local',
  enabled: true,
  consented: true,
  apiKey: 'azure-secret-key',
};

const proxyConfig: ExternalTtsRuntimeConfig = {
  ...azureConfig,
  providerKind: 'openai-speech',
  endpoint: 'https://tts.example.com/v1/audio/speech',
  apiKey: 'proxy-secret-key',
};

function audioFetcher(status = 200, bytes = new Uint8Array([1, 2, 3, 4])) {
  return vi.fn(async () => ({
    status,
    async arrayBuffer() { return bytes.buffer; },
  })) as unknown as TtsFetchLike;
}

describe('external TTS request building', () => {
  it('TTS-R02b posts SSML to the official regional Azure endpoint with the subscription key header', async () => {
    const fetcher = audioFetcher();
    await requestExternalTtsAudio(azureConfig, 'Olá mundo', fetcher);

    const [url, init] = (fetcher as unknown as ReturnType<typeof vi.fn>).mock.calls[0];
    expect(url).toBe('https://brazilsouth.tts.speech.microsoft.com/cognitiveservices/v1');
    expect(init.headers['ocp-apim-subscription-key']).toBe('azure-secret-key');
    expect(init.body).toContain('pt-BR-FranciscaNeural');
    expect(init.body).toContain('Olá mundo');
    expect(init.body).toContain('<speak');
  });

  it('TTS-R02a posts OpenAI-compatible JSON with input voice and bearer key', async () => {
    const fetcher = audioFetcher();
    await requestExternalTtsAudio(proxyConfig, 'Olá mundo', fetcher);

    const [url, init] = (fetcher as unknown as ReturnType<typeof vi.fn>).mock.calls[0];
    expect(url).toBe('https://tts.example.com/v1/audio/speech');
    expect(init.headers.authorization).toBe('Bearer proxy-secret-key');
    const body = JSON.parse(init.body);
    expect(body.input).toBe('Olá mundo');
    expect(body.voice).toBe('pt-BR-FranciscaNeural');
  });

  it('TTS-R04a caps narration text and never includes page content beyond the provided text', async () => {
    const fetcher = audioFetcher();
    await requestExternalTtsAudio(proxyConfig, 'x'.repeat(6000), fetcher);

    const [, init] = (fetcher as unknown as ReturnType<typeof vi.fn>).mock.calls[0];
    const body = JSON.parse(init.body);
    expect(body.input).toHaveLength(maximumNarrationCharacters);
    expect(Object.keys(body).sort()).toEqual(['input', 'model', 'response_format', 'voice']);
  });

  it('TTS-R02b escapes SSML special characters in narration text', async () => {
    const fetcher = audioFetcher();
    await requestExternalTtsAudio(azureConfig, '5 < 6 & "aspas"', fetcher);
    const [, init] = (fetcher as unknown as ReturnType<typeof vi.fn>).mock.calls[0];
    expect(init.body).toContain('&lt;');
    expect(init.body).not.toContain('5 < 6');
  });
});

describe('external TTS resilience', () => {
  it('TTS-R04b retries once on 5xx and never retries on 4xx', async () => {
    let calls = 0;
    const flaky = (async () => {
      calls += 1;
      return { status: calls === 1 ? 500 : 200, async arrayBuffer() { return new Uint8Array([1]).buffer; } };
    }) as TtsFetchLike;
    const result = await requestExternalTtsAudio(proxyConfig, 'texto', flaky);
    expect(result.audioBase64).toBeTruthy();
    expect(calls).toBe(2);

    let calls4xx = 0;
    const failing = (async () => {
      calls4xx += 1;
      return { status: 401, async arrayBuffer() { return new ArrayBuffer(0); } };
    }) as TtsFetchLike;
    await expect(requestExternalTtsAudio(proxyConfig, 'texto', failing)).rejects.toThrow();
    expect(calls4xx).toBe(1);
  });

  it('TTS-R04c public errors never expose the key', () => {
    expect(publicTtsError(new Error('network down'))).not.toContain('proxy-secret-key');
  });

  it('TTS-R01 returns unavailable when external voice is not configured or disabled', async () => {
    const { api } = browserApiMock();
    const result = await speakExternalTts(api, 'texto', audioFetcher());
    expect(result.ok).toBe(false);
    expect(result.unavailable).toBe(true);
  });

  it('TTS-R06 test action confirms the connection without exposing the key and reports non-sensitive errors', async () => {
    const { api } = browserApiMock();
    await api.storage.local.set({
      externalTtsConfig: { ...proxyConfig, apiKey: undefined },
      externalTtsKey: 'proxy-secret-key',
    });
    const success = await testExternalTtsConnection(api, audioFetcher());
    expect(success.ok).toBe(true);

    const failure = await testExternalTtsConnection(api, audioFetcher(401));
    expect(failure.ok).toBe(false);
    expect(failure.error).toBeTruthy();
    expect(failure.error).not.toContain('proxy-secret-key');
  });

  it('TTS-R04 speaks through the background when configured and enabled', async () => {
    const { api } = browserApiMock();
    await api.storage.local.set({
      externalTtsConfig: { ...proxyConfig, apiKey: undefined },
      externalTtsKey: 'proxy-secret-key',
    });
    const result = await speakExternalTts(api, 'texto de teste', audioFetcher());
    expect(result.ok).toBe(true);
    expect(result.audioBase64).toBeTruthy();
    expect(result.mimeType).toBe('audio/mpeg');
  });
});
