import { describe, expect, it, vi } from 'vitest';
import type { BrowserApi } from '../lib/browserApi';
import { PopupController } from './index';
import { summaryReadyMessageType } from '../lib/protocol';

interface MockOptions {
  url?: string;
  tabId?: number;
  sendResponse?: unknown;
  sendFails?: boolean;
}

function browserApiMock(options: MockOptions = {}) {
  const localData: Record<string, unknown> = {};
  const sentToTab: unknown[] = [];
  const runtimeMessages: unknown[] = [];
  const openOptions = vi.fn();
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
    storage: { local: area(localData), sync: area({}) },
    runtime: {
      openOptionsPage: openOptions,
      sendMessage: vi.fn(async (message: unknown) => {
        runtimeMessages.push(message);
        return { ok: true };
      }),
      onMessage: { addListener() {} },
    },
    tabs: {
      async query() {
        return [{ id: options.tabId ?? 7, url: options.url ?? 'https://example.com/artigo' }];
      },
      sendMessage: vi.fn(async (_tab: number, message: unknown) => {
        sentToTab.push(message);
        if (options.sendFails) throw new Error('no receiver');
        return options.sendResponse;
      }),
    },
  } as unknown as BrowserApi;
  return { api, localData, sentToTab, runtimeMessages, openOptions };
}

async function flush(): Promise<void> {
  for (let index = 0; index < 10; index += 1) {
    await Promise.resolve();
  }
}

async function makePopup(options: MockOptions = {}, confirmResult = true) {
  const mocks = browserApiMock(options);
  const root = document.createElement('main');
  const controller = new PopupController(root, mocks.api, () => confirmResult);
  await flush();
  return { ...mocks, root, controller };
}

describe('browser action popup', () => {
  it('BRW-R15 BRW-R15a exposes pet visibility processing reading alerts narration cache clearing and settings access', async () => {
    const { root } = await makePopup();
    const text = root.textContent ?? '';
    for (const expected of ['Anjo visível', 'Processamento automático', 'Ler página agora', 'Testar alerta', 'Ouvir', 'Pausar narração', 'Parar narração', 'Limpar dados de processamento', 'Configurações de IA']) {
      expect(text).toContain(expected);
    }
    expect(root.textContent).toContain('Origem: https://example.com');
  });

  it('BRW-R15c uses labelled native controls with a status region', async () => {
    const { root } = await makePopup();
    expect(root.querySelector('label input[type="checkbox"]')).not.toBeNull();
    expect(root.querySelector('[role="status"]')).not.toBeNull();
    for (const button of root.querySelectorAll('button')) {
      expect(button.getAttribute('aria-label')).toBeTruthy();
    }
  });

  it('BRW-R04 disabling processing saves a per-origin preference', async () => {
    const { root, localData } = await makePopup();
    const processing = root.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')[1];
    processing.checked = false;
    processing.dispatchEvent(new Event('change'));
    await flush();

    const preferences = localData.sitePreferences as Record<string, { processingEnabled?: boolean }>;
    expect(preferences['https://example.com'].processingEnabled).toBe(false);
  });

  it('BRW-R15a clearing the cache requires confirmation and calls the background', async () => {
    const { root, runtimeMessages } = await makePopup({}, true);
    const clear = [...root.querySelectorAll('button')].find((b) => b.textContent === 'Limpar dados de processamento')!;
    clear.click();
    await flush();
    expect(runtimeMessages).toHaveLength(1);

    const denied = await makePopup({}, false);
    const clear2 = [...denied.root.querySelectorAll('button')].find((b) => b.textContent === 'Limpar dados de processamento')!;
    clear2.click();
    await flush();
    expect(denied.runtimeMessages).toHaveLength(0);
    expect(denied.root.textContent).toContain('Limpeza cancelada');
  });

  it('BRW-R15a settings access opens the options page from the popup menu', async () => {
    const { root, openOptions } = await makePopup();
    const settings = [...root.querySelectorAll('button')].find((b) => b.textContent === 'Configurações de IA')!;
    settings.click();
    expect(openOptions).toHaveBeenCalledTimes(1);
  });

  it('BRW-R15d shows a success state when reading produces a summary', async () => {
    const { root } = await makePopup({ sendResponse: { type: summaryReadyMessageType } });
    const read = [...root.querySelectorAll('button')].find((b) => b.textContent === 'Ler página agora')!;
    read.click();
    await flush();
    expect(root.textContent).toContain('Resumo pronto na página.');
  });

  it('BRW-R15d shows empty and error states without sensitive details', async () => {
    const empty = await makePopup({ sendResponse: { type: 'vy-eangel.summary-empty' } });
    const read = [...empty.root.querySelectorAll('button')].find((b) => b.textContent === 'Ler página agora')!;
    read.click();
    await flush();
    expect(empty.root.textContent).toContain('Nenhum conteúdo legível');

    const failing = await makePopup({ sendFails: true });
    const read2 = [...failing.root.querySelectorAll('button')].find((b) => b.textContent === 'Ler página agora')!;
    read2.click();
    await flush();
    expect(failing.root.textContent).toContain('Não foi possível falar com a página');
  });

  it('BRW-R15d shows an unavailable state on browser-internal pages', async () => {
    const { root } = await makePopup({ url: 'chrome://extensions' });
    expect(root.textContent).toContain('Nenhuma página normal ativa');
  });

  it('BRW-R15a narration controls send commands to the active tab', async () => {
    const { root, sentToTab } = await makePopup();
    const listen = [...root.querySelectorAll('button')].find((b) => b.textContent === 'Ouvir')!;
    listen.click();
    await flush();
    expect(sentToTab[0]).toEqual({ type: 'vy-eangel.popup-narration', action: 'listen' });
  });
});
