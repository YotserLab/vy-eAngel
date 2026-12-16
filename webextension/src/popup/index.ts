import { getBrowserApi, type BrowserApi } from '../lib/browserApi';
import {
  clearProcessingCacheMessageType,
  popupNarrationMessageType,
  popupReadPageMessageType,
  popupTestAlertMessageType,
  summaryReadyMessageType,
  type ClearProcessingCacheResult,
} from '../lib/protocol';
import { isPetEnabledForUrl, isProcessingEnabledForUrl, normalizeSiteOrigin, readSitePreferences, saveSitePreference } from '../lib/sitePrefs';

function labelled(toggle: HTMLInputElement, text: string): HTMLLabelElement {
  const label = document.createElement('label');
  label.style.display = 'block';
  label.style.margin = '8px 0';
  label.append(toggle, ` ${text}`);
  return label;
}

function actionButton(text: string): HTMLButtonElement {
  const button = document.createElement('button');
  button.type = 'button';
  button.textContent = text;
  button.setAttribute('aria-label', text);
  button.style.display = 'block';
  button.style.margin = '6px 0';
  return button;
}

export interface PopupElements {
  petEnabled: HTMLInputElement;
  processingEnabled: HTMLInputElement;
  readPage: HTMLButtonElement;
  testAlert: HTMLButtonElement;
  listen: HTMLButtonElement;
  pauseNarration: HTMLButtonElement;
  stopNarration: HTMLButtonElement;
  clearCache: HTMLButtonElement;
  openSettings: HTMLButtonElement;
  status: HTMLParagraphElement;
  originLabel: HTMLParagraphElement;
}

// BRW-R15 and BRW-R15a: the popup menu exposes pet visibility, reading, alerts, narration, per-origin controls, cache clearing and AI settings access.
export class PopupController {
  private busy = false;
  readonly elements: PopupElements;

  constructor(
    root: HTMLElement,
    private readonly api: BrowserApi,
    private readonly confirmAction: (message: string) => boolean = (message) => window.confirm(message),
  ) {
    root.style.font = '14px sans-serif';
    root.style.minWidth = '260px';
    root.style.padding = '8px';

    const title = document.createElement('h1');
    title.textContent = 'vy-eAngel';
    title.style.fontSize = '16px';

    this.elements = {
      petEnabled: document.createElement('input'),
      processingEnabled: document.createElement('input'),
      readPage: actionButton('Ler página agora'),
      testAlert: actionButton('Testar alerta'),
      listen: actionButton('Ouvir'),
      pauseNarration: actionButton('Pausar narração'),
      stopNarration: actionButton('Parar narração'),
      clearCache: actionButton('Limpar dados de processamento'),
      openSettings: actionButton('Configurações de IA'),
      status: document.createElement('p'),
      originLabel: document.createElement('p'),
    };
    this.elements.petEnabled.type = 'checkbox';
    this.elements.processingEnabled.type = 'checkbox';
    this.elements.status.setAttribute('role', 'status');
    this.elements.originLabel.style.color = '#444444';

    const narrationLabel = document.createElement('p');
    narrationLabel.textContent = 'Narração:';
    narrationLabel.style.margin = '8px 0 0';

    root.append(
      title,
      this.elements.originLabel,
      labelled(this.elements.petEnabled, 'Anjo visível nesta origem'),
      labelled(this.elements.processingEnabled, 'Processamento automático nesta origem'),
      this.elements.readPage,
      this.elements.testAlert,
      narrationLabel,
      this.elements.listen,
      this.elements.pauseNarration,
      this.elements.stopNarration,
      this.elements.clearCache,
      this.elements.openSettings,
      this.elements.status,
    );

    this.elements.petEnabled.addEventListener('change', () => void this.saveToggle('petEnabled'));
    this.elements.processingEnabled.addEventListener('change', () => void this.saveToggle('processingEnabled'));
    this.elements.readPage.addEventListener('click', () => void this.readPageNow());
    this.elements.testAlert.addEventListener('click', () => void this.sendToActiveTab({ type: popupTestAlertMessageType }, 'Alerta de teste enviado.'));
    this.elements.listen.addEventListener('click', () => void this.sendNarration('listen'));
    this.elements.pauseNarration.addEventListener('click', () => void this.sendNarration('pause'));
    this.elements.stopNarration.addEventListener('click', () => void this.sendNarration('stop'));
    this.elements.clearCache.addEventListener('click', () => void this.clearCache());
    this.elements.openSettings.addEventListener('click', () => this.openSettings());

    void this.load();
  }

  private origin: string | null = null;
  private activeTabId: number | null = null;

  private setStatus(message: string): void {
    // BRW-R15d
    this.elements.status.textContent = message;
  }

  private async load(): Promise<void> {
    // BRW-R15d
    this.setStatus('Carregando…');
    const tabs = await this.api.tabs.query({ active: true, currentWindow: true });
    const tab = tabs[0];
    const origin = tab?.url ? normalizeSiteOrigin(tab.url) : null;
    this.origin = origin;
    this.activeTabId = typeof tab?.id === 'number' ? tab.id : null;

    if (!origin) {
      // BRW-R15d
      this.setStatus('Nenhuma página normal ativa nesta aba.');
      this.elements.originLabel.textContent = 'Origem indisponível';
      this.elements.petEnabled.disabled = true;
      this.elements.processingEnabled.disabled = true;
      return;
    }

    this.elements.originLabel.textContent = `Origem: ${origin}`;
    const preferences = await readSitePreferences(this.api);
    this.elements.petEnabled.checked = isPetEnabledForUrl(origin, preferences);
    this.elements.processingEnabled.checked = isProcessingEnabledForUrl(origin, preferences);
    this.setStatus('');
  }

  private async saveToggle(kind: 'petEnabled' | 'processingEnabled'): Promise<void> {
    if (!this.origin) {
      return;
    }
    // BRW-R04
    await saveSitePreference(this.api, this.origin, { [kind]: this.elements[kind].checked });
    this.setStatus('Preferência salva.');
  }

  private async sendToActiveTab(message: unknown, successMessage: string): Promise<void> {
    if (this.busy) {
      return;
    }
    if (this.activeTabId === null) {
      this.setStatus('Nenhuma aba ativa disponível.');
      return;
    }
    this.busy = true;
    this.setStatus('Enviando…');
    try {
      await this.api.tabs.sendMessage(this.activeTabId, message);
      this.setStatus(successMessage);
    } catch {
      // BRW-R15d
      this.setStatus('Não foi possível falar com a página. Recarregue a aba.');
    } finally {
      this.busy = false;
    }
  }

  private async readPageNow(): Promise<void> {
    if (this.activeTabId === null) {
      this.setStatus('Nenhuma aba ativa disponível.');
      return;
    }
    this.busy = true;
    this.setStatus('Processando página…');
    try {
      const response = await this.api.tabs.sendMessage(this.activeTabId, { type: popupReadPageMessageType }) as { type?: string } | undefined;
      // BRW-R15d
      if (response?.type === summaryReadyMessageType) {
        this.setStatus('Resumo pronto na página.');
      } else {
        this.setStatus('Nenhum conteúdo legível encontrado nesta página.');
      }
    } catch {
      this.setStatus('Não foi possível falar com a página. Recarregue a aba.');
    } finally {
      this.busy = false;
    }
  }

  private async sendNarration(action: 'listen' | 'pause' | 'stop'): Promise<void> {
    const labels = { listen: 'Narração solicitada.', pause: 'Pausa solicitada.', stop: 'Parada solicitada.' };
    await this.sendToActiveTab({ type: popupNarrationMessageType, action }, labels[action]);
  }

  private async clearCache(): Promise<void> {
    // BRW-R15a
    if (!this.confirmAction('Limpar todos os dados de processamento em cache?')) {
      this.setStatus('Limpeza cancelada.');
      return;
    }
    const result = await this.api.runtime.sendMessage({ type: clearProcessingCacheMessageType }) as ClearProcessingCacheResult | undefined;
    this.setStatus(result?.ok ? 'Dados de processamento limpos.' : 'Não foi possível limpar os dados.');
  }

  private openSettings(): void {
    // BRW-R15a
    this.api.runtime.openOptionsPage?.();
    this.setStatus('Abrindo configurações…');
  }
}

export function mountPopup(root: HTMLElement, api: BrowserApi): PopupController {
  return new PopupController(root, api);
}

const runningInTest = typeof process !== 'undefined' && process.env.VITEST === 'true';
if (!runningInTest) {
  const root = document.getElementById('app') ?? document.body;
  const api = getBrowserApi();
  if (api) {
    mountPopup(root, api);
  }
}
