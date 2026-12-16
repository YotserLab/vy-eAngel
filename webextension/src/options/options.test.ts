import { describe, expect, it, vi } from 'vitest';
import type { BrowserApi } from '../lib/browserApi';
import { OptionsController } from './index';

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
  return {
    localData,
    syncData,
    api: {
      storage: { local: area(localData), sync: area(syncData) },
      runtime: {
        sendMessage: vi.fn(async () => ({ ok: true })),
        onMessage: { addListener() {} },
      },
      tabs: {
        async query() { return []; },
        async sendMessage() { return undefined; },
      },
    } as unknown as BrowserApi,
  };
}

function fillValid(root: HTMLElement): void {
  (root.querySelector('select') as HTMLSelectElement).value = 'openai';
  (root.querySelector('input[name="model"]') as HTMLInputElement).value = 'gpt-4o-mini';
  (root.querySelector('input[name="apiKey"]') as HTMLInputElement).value = 'secret-test-key';
  (root.querySelector('input[name="keyStorage"][value="local"]') as HTMLInputElement).checked = true;
  (root.querySelector('input[name="privacyAcknowledged"]') as HTMLInputElement).checked = true;
}

describe('AI options page', () => {
  it('BRW-R10 renders all preset providers and a custom OpenAI-compatible endpoint option', () => {
    const { api } = browserApiMock();
    const root = document.createElement('main');
    new OptionsController(root, api);

    const options = [...root.querySelectorAll('select option')].map((option) => option.textContent);
    expect(options.join(' ')).toContain('Google Gemini');
    expect(options.join(' ')).toContain('Groq');
    expect(options.join(' ')).toContain('OpenRouter');
    expect(options.join(' ')).toContain('DeepSeek');
    expect(options.join(' ')).toContain('OpenAI');
    expect(options.join(' ')).toContain('Mistral');
    expect(options.join(' ')).toContain('personalizado');
  });

  it('BRW-R11 shows provider-specific key creation help and privacy acknowledgement', () => {
    const { api } = browserApiMock();
    const root = document.createElement('main');
    new OptionsController(root, api);

    expect(root.textContent).toContain('Abrir página para criar chave');
    expect(root.textContent).toContain('Crie uma secret key');
    expect(root.textContent).toContain('texto extraído do artigo será enviado');
  });

  it('BRW-R15b shows per-field validation errors without saving invalid input', async () => {
    const { api, localData } = browserApiMock();
    const root = document.createElement('main');
    const controller = new OptionsController(root, api);

    await controller.submit(false);

    expect(root.textContent).toContain('Informe a chave de API');
    expect(root.textContent).toContain('Escolha explicitamente');
    expect(root.textContent).toContain('Corrija os campos indicados');
    expect(localData.aiProviderConfig).toBeUndefined();
  });

  it('BRW-R12 saves valid configuration and clears the key input without storing the key in metadata', async () => {
    const { api, localData } = browserApiMock();
    const root = document.createElement('main');
    const controller = new OptionsController(root, api);
    fillValid(root);

    await controller.submit(false);

    expect(localData.aiProviderKey).toBe('secret-test-key');
    expect(JSON.stringify(localData.aiProviderConfig)).not.toContain('secret-test-key');
    expect((root.querySelector('input[name="apiKey"]') as HTMLInputElement).value).toBe('');
  });

  it('BRW-R15b blocks duplicate save or test submissions while one is in progress', async () => {
    const { api } = browserApiMock();
    const root = document.createElement('main');
    const controller = new OptionsController(root, api);
    fillValid(root);

    let release!: () => void;
    api.storage.local.set = (items: Record<string, unknown>) => new Promise<void>((resolve) => {
      Object.assign((api.storage.local as unknown as { data?: Record<string, unknown> }).data ?? {}, items);
      release = () => resolve();
    });
    void controller.submit(false);
    await Promise.resolve();
    await controller.submit(false);

    expect(controller.isBusy).toBe(true);
    release();
  });
});

describe('external TTS options section', () => {
  it('TTS-R01 renders the optional external voice section disabled by default with neural voice hints', () => {
    const { api } = browserApiMock();
    const root = document.createElement('main');
    new OptionsController(root, api);

    expect(root.textContent).toContain('Voz neural externa (opcional)');
    expect(root.textContent).toContain('pt-BR-FranciscaNeural');
    expect(root.textContent).toContain('Azure Speech oficial');
    expect((root.querySelector('input[name="ttsEnabled"]') as HTMLInputElement).checked).toBe(false);
  });

  it('TTS-R03 requires consent and explicit storage before saving enabled external voice', async () => {
    const { api, localData } = browserApiMock();
    const root = document.createElement('main');
    const controller = new OptionsController(root, api);
    (root.querySelector('input[name="ttsVoice"]') as HTMLInputElement).value = 'pt-BR-FranciscaNeural';
    (root.querySelector('input[name="ttsRegion"]') as HTMLInputElement).value = 'brazilsouth';
    (root.querySelector('input[name="ttsApiKey"]') as HTMLInputElement).value = 'azure-key';
    (root.querySelector('input[name="ttsEnabled"]') as HTMLInputElement).checked = true;
    (root.querySelector('select[name="ttsProviderKind"]') as HTMLSelectElement).value = 'azure-speech';

    await controller.submitTts(false);

    expect(root.textContent).toContain('Confirme que entendeu o envio do texto narrado');
    expect(localData.externalTtsConfig).toBeUndefined();
  });

  it('TTS-R02c saves a valid Azure configuration and clears the key input', async () => {
    const { api, localData } = browserApiMock();
    const root = document.createElement('main');
    const controller = new OptionsController(root, api);
    (root.querySelector('select[name="ttsProviderKind"]') as HTMLSelectElement).value = 'azure-speech';
    (root.querySelector('input[name="ttsVoice"]') as HTMLInputElement).value = 'pt-BR-AntonioNeural';
    (root.querySelector('input[name="ttsRegion"]') as HTMLInputElement).value = 'brazilsouth';
    (root.querySelector('input[name="ttsApiKey"]') as HTMLInputElement).value = 'azure-key-secret';
    (root.querySelector('input[name="ttsEnabled"]') as HTMLInputElement).checked = true;
    (root.querySelector('input[name="ttsConsented"]') as HTMLInputElement).checked = true;
    (root.querySelector('input[name="ttsKeyStorage"][value="local"]') as HTMLInputElement).checked = true;

    await controller.submitTts(false);

    expect(localData.externalTtsKey).toBe('azure-key-secret');
    expect(JSON.stringify(localData.externalTtsConfig)).not.toContain('azure-key-secret');
    expect((root.querySelector('input[name="ttsApiKey"]') as HTMLInputElement).value).toBe('');
    expect(root.textContent).toContain('Configuração de voz salva.');
  });
});
