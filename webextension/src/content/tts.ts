import type { StorageAreaApi } from '../lib/browserApi';

export interface TtsSettings {
  voiceName: string | null;
  rate: number;
  pitch: number;
  volume: number;
}

export type TtsPlaybackState = 'idle' | 'speaking' | 'paused' | 'stopped';
export type TtsStartResult = 'started' | 'blocked' | 'unavailable' | 'failed';

export interface UtteranceLike {
  text: string;
  voice: SpeechSynthesisVoice | null;
  rate: number;
  pitch: number;
  volume: number;
  onstart: (() => void) | null;
  onend: (() => void) | null;
  onerror: ((event: { error?: string }) => void) | null;
}

export interface SpeechEngineLike {
  speaking: boolean;
  paused: boolean;
  speak(utterance: UtteranceLike): void;
  cancel(): void;
  pause(): void;
  resume(): void;
  getVoices(): SpeechSynthesisVoice[];
}

export const defaultTtsSettings: TtsSettings = {
  voiceName: null,
  rate: 1,
  pitch: 1,
  volume: 1,
};

const ttsSettingsKey = 'ttsSettings';

function clampNumber(value: unknown, fallback: number, min: number, max: number): number {
  const number = typeof value === 'number' && Number.isFinite(value) ? value : fallback;
  return Math.min(max, Math.max(min, number));
}

export function normalizeTtsSettings(value: unknown): TtsSettings {
  const record = typeof value === 'object' && value !== null ? value as Record<string, unknown> : {};
  // BRW-R08a
  return {
    voiceName: typeof record.voiceName === 'string' && record.voiceName ? record.voiceName : null,
    rate: clampNumber(record.rate, defaultTtsSettings.rate, 0.5, 2),
    pitch: clampNumber(record.pitch, defaultTtsSettings.pitch, 0, 2),
    volume: clampNumber(record.volume, defaultTtsSettings.volume, 0, 1),
  };
}

export async function loadTtsSettings(storage: StorageAreaApi): Promise<TtsSettings> {
  const stored = await storage.get(ttsSettingsKey);
  return normalizeTtsSettings(stored[ttsSettingsKey]);
}

export async function saveTtsSettings(storage: StorageAreaApi, settings: TtsSettings): Promise<void> {
  // BRW-R08
  await storage.set({ [ttsSettingsKey]: normalizeTtsSettings(settings) });
}

function browserSpeechEngine(): SpeechEngineLike | null {
  return typeof window !== 'undefined' && 'speechSynthesis' in window
    ? window.speechSynthesis as unknown as SpeechEngineLike
    : null;
}

function browserUtterance(text: string): UtteranceLike | null {
  if (typeof SpeechSynthesisUtterance === 'undefined') {
    return null;
  }
  return new SpeechSynthesisUtterance(text) as UtteranceLike;
}

function voiceQualityScore(voice: SpeechSynthesisVoice): number {
  // BRW-R08b: natural and neural voices (Google, Microsoft, online) are preferred over robotic local system voices.
  let score = 0;
  if (/google|microsoft|neural|natural|online/i.test(voice.name)) {
    score += 2;
  }
  if (!voice.localService) {
    score += 1;
  }
  return score;
}

function bestVoice(candidates: SpeechSynthesisVoice[]): SpeechSynthesisVoice | undefined {
  return [...candidates].sort((first, second) => voiceQualityScore(second) - voiceQualityScore(first))[0];
}

// BRW-R08b
export function selectVoiceForLanguage(voices: SpeechSynthesisVoice[], pageLanguage: string): SpeechSynthesisVoice | null {
  const normalize = (value: string): string => value.toLowerCase().replace('_', '-');
  const page = normalize(pageLanguage || '');
  const fallback = 'pt-br';
  const exact = (lang: string): SpeechSynthesisVoice[] =>
    voices.filter((voice) => normalize(voice.lang) === lang);
  const prefix = (lang: string): SpeechSynthesisVoice[] =>
    voices.filter((voice) => normalize(voice.lang).startsWith(lang.split('-')[0]));

  if (page && page !== 'und') {
    const match = bestVoice(exact(page)) ?? bestVoice(prefix(page));
    if (match) {
      return match;
    }
  }
  return bestVoice(exact(fallback)) ?? bestVoice(prefix(fallback)) ?? null;
}

// BRW-R08b
export function onVoicesChanged(callback: () => void): () => void {
  if (typeof window === 'undefined' || !('speechSynthesis' in window)) {
    return () => {};
  }
  const engine = window.speechSynthesis as unknown as EventTarget;
  const handler = (): void => callback();
  engine.addEventListener('voiceschanged', handler);
  return () => engine.removeEventListener('voiceschanged', handler);
}

export class BrowserTtsController {
  private playbackState: TtsPlaybackState = 'idle';
  private activeUtterance: UtteranceLike | null = null;

  constructor(
    private readonly engine: SpeechEngineLike | null = browserSpeechEngine(),
    private settings: TtsSettings = defaultTtsSettings,
    private readonly makeUtterance: (text: string) => UtteranceLike | null = browserUtterance,
  ) {}

  get state(): TtsPlaybackState {
    return this.playbackState;
  }

  get voices(): SpeechSynthesisVoice[] {
    // BRW-R08
    return this.engine?.getVoices() ?? [];
  }

  updateSettings(settings: TtsSettings): void {
    // BRW-R08
    this.settings = normalizeTtsSettings(settings);
  }

  async play(text: string, automatic: boolean, pageLanguage = ""): Promise<TtsStartResult> {
    // BRW-R08
    if (!this.engine || !text.trim()) {
      return 'unavailable';
    }
    const engine = this.engine;
    const utterance = this.makeUtterance(text);
    if (!engine || !utterance) {
      return 'unavailable';
    }

    const voices = this.voices;
    // BRW-R08b: an explicit user voice choice wins; otherwise the detected page language is used with a pt-BR fallback.
    utterance.voice = voices.find((voice) => voice.name === this.settings.voiceName)
      ?? selectVoiceForLanguage(voices, pageLanguage);
    utterance.rate = this.settings.rate;
    utterance.pitch = this.settings.pitch;
    utterance.volume = this.settings.volume;

    return new Promise((resolve) => {
      let settled = false;
      const finish = (result: TtsStartResult): void => {
        if (!settled) {
          settled = true;
          resolve(result);
        }
      };
      const timer = setTimeout(() => {
        // BRW-R09
        finish(automatic ? 'blocked' : 'failed');
      }, 800);

      utterance.onstart = () => {
        clearTimeout(timer);
        this.playbackState = 'speaking';
        this.activeUtterance = utterance;
        finish('started');
      };
      utterance.onerror = (event) => {
        clearTimeout(timer);
        this.playbackState = 'idle';
        // BRW-R09
        finish(automatic && event.error === 'not-allowed' ? 'blocked' : 'failed');
      };
      utterance.onend = () => {
        if (this.activeUtterance === utterance) {
          this.playbackState = 'idle';
          this.activeUtterance = null;
        }
      };

      try {
        engine.cancel();
        engine.speak(utterance);
      } catch {
        clearTimeout(timer);
        // BRW-R09
        finish(automatic ? 'blocked' : 'failed');
      }
    });
  }

  pause(): void {
    // BRW-R08
    if (this.playbackState === 'speaking') {
      this.engine?.pause();
      this.playbackState = 'paused';
    }
  }

  resume(): void {
    // BRW-R08
    if (this.playbackState === 'paused') {
      this.engine?.resume();
      this.playbackState = 'speaking';
    }
  }

  stop(): void {
    // BRW-R08
    this.engine?.cancel();
    this.activeUtterance = null;
    this.playbackState = 'stopped';
  }
}

export function createBrowserTtsController(): BrowserTtsController {
  return new BrowserTtsController();
}

export interface NarrationShortcutHandlers {
  togglePlayPause(): void;
  stop(): void;
}

export const narrationShortcutToggle = 'alt+shift+p';
export const narrationShortcutStop = 'alt+shift+s';

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  const tag = target.tagName.toLowerCase();
  // BRW-R08c
  return tag === 'input' || tag === 'textarea' || tag === 'select' || target.isContentEditable;
}

// BRW-R08c
export function attachNarrationKeyboardShortcuts(
  handlers: NarrationShortcutHandlers,
  target: Document | HTMLElement = document,
): () => void {
  const listener = (event: Event): void => {
    const key = event as KeyboardEvent;
    if (!key.altKey || !key.shiftKey || isEditableTarget(key.target)) {
      return;
    }
    const combo = `alt+shift+${key.key.toLowerCase()}`;
    if (combo === narrationShortcutToggle) {
      key.preventDefault();
      handlers.togglePlayPause();
    } else if (combo === narrationShortcutStop) {
      key.preventDefault();
      handlers.stop();
    }
  };
  target.addEventListener('keydown', listener);
  return () => target.removeEventListener('keydown', listener);
}
