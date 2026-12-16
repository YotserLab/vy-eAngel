import { getBrowserApi, type BrowserApi, type StorageAreaApi } from '../lib/browserApi';
import { isProcessingEnabledForUrl, normalizeSiteOrigin, readSitePreferences, type SitePreferences } from '../lib/sitePrefs';
import {
  createBrowserPet,
  dragBrowserPetTo,
  releaseBrowserPet,
  setBrowserCursor,
  startBrowserDrag,
  triggerBrowserWave,
  updateBrowserPet,
  type BrowserPet,
  type RandomSource,
  type ViewportSize,
} from './petModel';
import { CanvasPainter, drawBrowserAlertScene, drawBrowserPet } from './render';
import { extractPageContent, pageExtractionMessageType, startAutomaticPageExtraction, type PageExtraction } from './extract';
import { popupNarrationMessageType, popupReadPageMessageType, popupTestAlertMessageType, summaryEmptyMessageType, summaryReadyMessageType, type PopupNarrationMessage, type SummaryReadyMessage } from '../lib/protocol';
import { NarrationControls } from './narrationUi';
import { attachNarrationKeyboardShortcuts, createBrowserTtsController, defaultTtsSettings, loadTtsSettings, onVoicesChanged, saveTtsSettings } from './tts';
import { HybridTtsController, type NarrationControllerLike } from './externalTts';

export interface OverlayHandle {
  host: HTMLDivElement;
  shadow: ShadowRoot;
  canvas: HTMLCanvasElement;
  controls: HTMLDivElement;
  destroy(): void;
  setCanvasBounds(x: number, y: number, width: number, height: number): void;
  setVisible(visible: boolean): void;
}

const hostId = 'vy-eangel-overlay-host';
const normalWidth = 96;
const normalHeight = 112;
const dragThresholdPixels = 6;

export function createOverlay(doc: Document = document): OverlayHandle {
  const existing = doc.getElementById(hostId);
  if (existing instanceof HTMLDivElement && existing.shadowRoot) {
    return readExistingOverlay(existing);
  }

  const host = doc.createElement('div');
  host.id = hostId;
  host.style.position = 'fixed';
  host.style.inset = '0';
  host.style.zIndex = '2147483647';
  host.style.pointerEvents = 'none';
  host.style.width = '100vw';
  host.style.height = '100vh';

  const shadow = host.attachShadow({ mode: 'open' });
  const style = doc.createElement('style');
  style.textContent = `
    canvas {
      position: absolute;
      left: 24px;
      top: 24px;
      width: 96px;
      height: 112px;
      touch-action: none;
    }
    .controls {
      position: absolute;
      right: 12px;
      bottom: 12px;
      pointer-events: none;
    }
    .controls > * {
      pointer-events: auto;
    }
  `;

  const canvas = doc.createElement('canvas');
  canvas.width = normalWidth;
  canvas.height = normalHeight;
  canvas.style.pointerEvents = 'auto';
  canvas.dataset.vyEangel = 'pet-canvas';
  canvas.setAttribute('aria-label', 'Anjo companheiro vy-eAngel');
  canvas.setAttribute('role', 'img');

  const controls = doc.createElement('div');
  controls.className = 'controls';
  controls.dataset.vyEangel = 'controls';

  shadow.append(style, canvas, controls);
  doc.body.appendChild(host);

  return makeOverlayHandle(host, shadow, canvas, controls);
}

function readExistingOverlay(host: HTMLDivElement): OverlayHandle {
  const shadow = host.shadowRoot as ShadowRoot;
  const canvas = shadow.querySelector('canvas');
  const controls = shadow.querySelector('.controls');
  if (!(canvas instanceof HTMLCanvasElement) || !(controls instanceof HTMLDivElement)) {
    throw new Error('vy-eAngel overlay is malformed');
  }
  return makeOverlayHandle(host, shadow, canvas, controls);
}

function makeOverlayHandle(
  host: HTMLDivElement,
  shadow: ShadowRoot,
  canvas: HTMLCanvasElement,
  controls: HTMLDivElement,
): OverlayHandle {
  return {
    host,
    shadow,
    canvas,
    controls,
    destroy() {
      host.remove();
    },
    setCanvasBounds(x, y, width, height) {
      canvas.style.left = `${Math.round(x)}px`;
      canvas.style.top = `${Math.round(y)}px`;
      canvas.style.width = `${Math.round(width)}px`;
      canvas.style.height = `${Math.round(height)}px`;
      canvas.width = Math.round(width);
      canvas.height = Math.round(height);
    },
    setVisible(visible) {
      canvas.hidden = !visible;
      controls.hidden = !visible;
    },
  };
}

export function mountOverlay(doc: Document = document): OverlayHandle {
  // BRW-R02
  return createOverlay(doc);
}

export function isInjectablePageUrl(rawUrl: string): boolean {
  try {
    const parsed = new URL(rawUrl);
    // BRW-R04
    return parsed.protocol === 'http:' || parsed.protocol === 'https:';
  } catch {
    return false;
  }
}

export function isPetInjectionAllowed(rawUrl: string, preferences: SitePreferences): boolean {
  // BRW-R04
  if (!isInjectablePageUrl(rawUrl)) {
    return false;
  }
  const origin = normalizeSiteOrigin(rawUrl);
  return origin !== null && preferences[origin]?.petEnabled !== false;
}

export class BrowserPetOverlayController {
  readonly pet: BrowserPet;
  private readonly random: RandomSource;
  private readonly viewportProvider: () => ViewportSize;
  private animationFrame = 0;
  private running = false;
  private alertUntilTick = 0;
  private pointerDown: { x: number; y: number; dragging: boolean } | null = null;
  private readonly tts: NarrationControllerLike;
  private readonly narration: NarrationControls;
  private narrationText = '';

  constructor(
    readonly overlay: OverlayHandle,
    random: RandomSource = Math.random,
    viewportProvider: () => ViewportSize = () => ({ width: window.innerWidth, height: window.innerHeight }),
    storage?: StorageAreaApi,
    ttsController: NarrationControllerLike = createBrowserTtsController(),
  ) {
    this.random = random;
    this.viewportProvider = viewportProvider;
    this.pet = createBrowserPet(this.viewportProvider(), this.random);
    overlay.canvas.addEventListener('pointerdown', this.handlePointerDown);
    overlay.canvas.addEventListener('pointermove', this.handlePointerMove);
    overlay.canvas.addEventListener('pointerup', this.handlePointerUp);
    overlay.canvas.addEventListener('pointercancel', this.handlePointerCancel);
    window.addEventListener('pointermove', this.handleCursorMove, { passive: true });
    window.addEventListener('resize', this.handleResize, { passive: true });
    this.tts = ttsController;
    this.narration = new NarrationControls(overlay.controls, {
      onListen: () => { void this.playNarration(false); },
      onPause: () => {
        this.tts.pause();
        this.narration.setPlaybackState(this.tts.state);
      },
      onResume: () => {
        this.tts.resume();
        this.narration.setPlaybackState(this.tts.state);
      },
      onStop: () => {
        this.tts.stop();
        this.narration.setPlaybackState(this.tts.state);
      },
      onSettingsChange: (settings) => {
        this.tts.updateSettings(settings);
        if (storage) {
          void saveTtsSettings(storage, settings).catch(() => undefined);
        }
      },
    }, defaultTtsSettings);
    this.narration.setVoices(this.tts.voices);
    // BRW-R08b: Chrome loads voices asynchronously, so the voice list is refreshed when the browser announces it.
    onVoicesChanged(() => this.narration.setVoices(this.tts.voices));
    // BRW-R08c
    attachNarrationKeyboardShortcuts({
      togglePlayPause: () => {
        if (this.tts.state === 'idle' || this.tts.state === 'stopped') {
          this.narrationListen();
        } else {
          this.narrationTogglePause();
        }
      },
      stop: () => this.narrationStop(),
    }, overlay.host.ownerDocument);
    if (storage) {
      void loadTtsSettings(storage).then((settings) => {
        this.tts.updateSettings(settings);
        this.narration.applySettings(settings);
      }).catch(() => undefined);
    }
    this.syncCanvas();
  }

  start(): void {
    if (this.running) {
      return;
    }
    this.running = true;
    const frame = (): void => {
      if (!this.running) {
        return;
      }
      this.step();
      this.animationFrame = window.requestAnimationFrame(frame);
    };
    this.animationFrame = window.requestAnimationFrame(frame);
  }

  stop(): void {
    this.running = false;
    window.cancelAnimationFrame(this.animationFrame);
  }

  destroy(): void {
    this.stop();
    this.overlay.canvas.removeEventListener('pointerdown', this.handlePointerDown);
    this.overlay.canvas.removeEventListener('pointermove', this.handlePointerMove);
    this.overlay.canvas.removeEventListener('pointerup', this.handlePointerUp);
    this.overlay.canvas.removeEventListener('pointercancel', this.handlePointerCancel);
    window.removeEventListener('pointermove', this.handleCursorMove);
    window.removeEventListener('resize', this.handleResize);
    this.overlay.destroy();
  }

  step(): void {
    updateBrowserPet(this.pet, this.viewportProvider(), this.random);
    if (this.alertUntilTick > 0 && this.pet.tick > this.alertUntilTick) {
      this.hideAlertPreview();
    }
    this.syncCanvas();
    this.render();
  }

  showAlertPreview(message: string): void {
    // BRW-R03c
    this.alertUntilTick = this.pet.tick + 720;
    this.renderAlert(message);
  }

  hideAlertPreview(): void {
    this.alertUntilTick = 0;
    this.syncCanvas();
    this.render();
  }

  get alertVisible(): boolean {
    return this.alertUntilTick > 0;
  }

  handleSummaryReady(summary: SummaryReadyMessage['summary']): void {
    this.narrationText = [summary.summary, ...summary.takeaways].filter(Boolean).join(' ');
    this.narration.showSummary(summary.summary);
    void this.playNarration(true);
  }

  narrationListen(): void {
    void this.playNarration(false);
  }

  narrationTogglePause(): void {
    if (this.tts.state === 'speaking') {
      this.tts.pause();
    } else if (this.tts.state === 'paused') {
      this.tts.resume();
    }
    this.narration.setPlaybackState(this.tts.state);
  }

  narrationStop(): void {
    this.tts.stop();
    this.narration.setPlaybackState(this.tts.state);
  }

  private async playNarration(automatic: boolean): Promise<void> {
    if (!this.narrationText) {
      return;
    }
    // BRW-R08b
    const pageLanguage = this.overlay.host.ownerDocument.documentElement?.lang ?? '';
    const result = await this.tts.play(this.narrationText, automatic, pageLanguage);
    // TTS-R04c
    const warning = 'lastWarning' in this.tts ? (this.tts as HybridTtsController).lastWarning : null;
    if (warning) {
      this.narration.showWarning(warning);
    }
    // BRW-R09
    if (result === 'blocked') {
      this.narration.showListenAction();
    } else if (result === 'unavailable') {
      this.narration.showUnavailable();
    }
    this.narration.setPlaybackState(this.tts.state);
  }

  private syncCanvas(): void {
    const viewport = this.viewportProvider();
    if (this.alertUntilTick > 0) {
      const width = Math.min(260, Math.max(120, viewport.width));
      const height = Math.min(200, Math.max(120, viewport.height));
      // BRW-R03c
      const x = Math.min(Math.max(this.pet.x, 0), Math.max(0, viewport.width - width));
      const y = Math.min(Math.max(this.pet.y, 0), Math.max(0, viewport.height - height));
      this.overlay.setCanvasBounds(x, y, width, height);
      return;
    }
    this.overlay.setCanvasBounds(this.pet.x, this.pet.y, normalWidth, normalHeight);
  }

  private render(): void {
    if (this.alertUntilTick > 0) {
      return;
    }
    const context = this.overlay.canvas.getContext('2d');
    if (!context) {
      return;
    }
    context.clearRect(0, 0, this.overlay.canvas.width, this.overlay.canvas.height);
    drawBrowserPet(new CanvasPainter(context), this.pet);
  }

  private renderAlert(message: string): void {
    this.syncCanvas();
    const context = this.overlay.canvas.getContext('2d');
    if (!context) {
      return;
    }
    context.clearRect(0, 0, this.overlay.canvas.width, this.overlay.canvas.height);
    // BRW-R03c
    drawBrowserAlertScene(new CanvasPainter(context), this.pet, message, this.overlay.canvas.width, this.overlay.canvas.height);
  }

  private readonly handlePointerDown = (event: PointerEvent): void => {
    this.pointerDown = { x: event.clientX, y: event.clientY, dragging: false };
    this.overlay.canvas.setPointerCapture?.(event.pointerId);
  };

  private readonly handlePointerMove = (event: PointerEvent): void => {
    if (!this.pointerDown) {
      return;
    }
    const distance = Math.hypot(event.clientX - this.pointerDown.x, event.clientY - this.pointerDown.y);
    if (!this.pointerDown.dragging && distance >= dragThresholdPixels) {
      this.pointerDown.dragging = true;
      startBrowserDrag(this.pet);
    }
    if (this.pointerDown.dragging) {
      dragBrowserPetTo(this.pet, this.viewportProvider(), event.clientX, event.clientY);
      this.syncCanvas();
      this.render();
    }
  };

  private readonly handlePointerUp = (event: PointerEvent): void => {
    const down = this.pointerDown;
    this.pointerDown = null;
    this.overlay.canvas.releasePointerCapture?.(event.pointerId);
    if (!down) {
      return;
    }
    // BRW-R03b
    if (down.dragging) {
      releaseBrowserPet(this.pet, this.viewportProvider(), this.random);
    } else {
      triggerBrowserWave(this.pet);
    }
    this.syncCanvas();
    this.render();
  };

  private readonly handlePointerCancel = (): void => {
    if (this.pointerDown?.dragging) {
      releaseBrowserPet(this.pet, this.viewportProvider(), this.random);
    }
    this.pointerDown = null;
  };

  private readonly handleCursorMove = (event: PointerEvent): void => {
    // BRW-R03b
    setBrowserCursor(this.pet, event.clientX, event.clientY);
  };

  private readonly handleResize = (): void => {
    updateBrowserPet(this.pet, this.viewportProvider(), this.random);
    this.syncCanvas();
  };
}

export async function bootstrapOverlay(
  api: BrowserApi | null = getBrowserApi(),
  doc: Document = document,
): Promise<BrowserPetOverlayController | null> {
  const preferences = await readSitePreferences(api);
  const petAllowed = isPetInjectionAllowed(doc.location.href, preferences);
  const processingAllowed = isProcessingEnabledForUrl(doc.location.href, preferences);
  // TTS-R05
  const narrationController = api ? new HybridTtsController(api, createBrowserTtsController()) : createBrowserTtsController();
  const controller = petAllowed ? new BrowserPetOverlayController(mountOverlay(doc), Math.random, undefined, api?.storage.local, narrationController) : null;
  controller?.start();

  const sendExtraction = (extraction: PageExtraction): Promise<unknown> =>
    api ? api.runtime.sendMessage({ type: pageExtractionMessageType, extraction }) : Promise.resolve(undefined);

  const handleSummaryResponse = (response: unknown): void => {
    const candidate = response as SummaryReadyMessage | undefined;
    if (candidate?.type === summaryReadyMessageType && candidate.summary) {
      controller?.handleSummaryReady(candidate.summary);
    }
  };

  // BRW-R06a
  if (api && processingAllowed) {
    startAutomaticPageExtraction((extraction) => {
      void sendExtraction(extraction).then(handleSummaryResponse).catch(() => undefined);
    }, doc);
  }

  // BRW-R15a: the content script answers popup menu actions for reading, alert preview and narration control.
  api?.runtime.onMessage.addListener((message, _sender, sendResponse) => {
    const candidate = message as { type?: unknown; action?: unknown };
    if (candidate?.type === popupTestAlertMessageType) {
      controller?.showAlertPreview('Teste de alerta do vy-eAngel.');
      sendResponse({ ok: true });
      return undefined;
    }
    if (candidate?.type === popupNarrationMessageType) {
      const action = (candidate as PopupNarrationMessage).action;
      if (action === 'listen') {
        controller?.narrationListen();
      } else if (action === 'pause') {
        controller?.narrationTogglePause();
      } else if (action === 'stop') {
        controller?.narrationStop();
      }
      sendResponse({ ok: true });
      return undefined;
    }
    if (candidate?.type === popupReadPageMessageType) {
      const extraction = extractPageContent(doc);
      if (!extraction) {
        sendResponse({ type: summaryEmptyMessageType, reason: 'unreadable' });
        return undefined;
      }
      void sendExtraction(extraction).then((response) => {
        handleSummaryResponse(response);
        sendResponse(response ?? { type: summaryEmptyMessageType, reason: 'unreadable' });
      }).catch(() => sendResponse({ type: summaryEmptyMessageType, reason: 'invalid' }));
      return true;
    }
    return undefined;
  });

  return controller;
}

const runningInTest = typeof process !== 'undefined' && process.env.VITEST === 'true';
if (!runningInTest && typeof window !== 'undefined') {
  void bootstrapOverlay();
}
