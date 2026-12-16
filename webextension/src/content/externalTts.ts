import type { BrowserApi } from '../lib/browserApi';
import { ttsSpeakMessageType, type TtsSpeakResult } from '../lib/protocol';
import type { BrowserTtsController, TtsPlaybackState, TtsSettings, TtsStartResult } from './tts';

export interface NarrationControllerLike {
  readonly state: TtsPlaybackState;
  readonly voices: SpeechSynthesisVoice[];
  play(text: string, automatic: boolean, pageLanguage?: string): Promise<TtsStartResult>;
  pause(): void;
  resume(): void;
  stop(): void;
  updateSettings(settings: TtsSettings): void;
}

export interface AudioElementLike {
  src: string;
  paused: boolean;
  onended: (() => void) | null;
  onerror: (() => void) | null;
  play(): Promise<void>;
  pause(): void;
}

export type AudioFactory = (src: string) => AudioElementLike;

function defaultAudioFactory(src: string): AudioElementLike {
  return new Audio(src) as AudioElementLike;
}

// TTS-R05: the hybrid controller keeps the narration interface identical whether audio comes from the external service or browser speechSynthesis.
export class HybridTtsController implements NarrationControllerLike {
  private playbackState: TtsPlaybackState = 'idle';
  private activeAudio: AudioElementLike | null = null;
  private usingExternal = false;
  private warning: string | null = null;

  constructor(
    private readonly api: BrowserApi | null,
    private readonly browserTts: BrowserTtsController,
    private readonly makeAudio: AudioFactory = defaultAudioFactory,
  ) {}

  get state(): TtsPlaybackState {
    // TTS-R05
    return this.usingExternal ? this.playbackState : this.browserTts.state;
  }

  get lastWarning(): string | null {
    return this.warning;
  }

  clearWarning(): void {
    this.warning = null;
  }

  get voices(): SpeechSynthesisVoice[] {
    return this.browserTts.voices;
  }

  updateSettings(settings: TtsSettings): void {
    this.browserTts.updateSettings(settings);
  }

  async play(text: string, automatic: boolean, pageLanguage = ''): Promise<TtsStartResult> {
    this.warning = null;
    if (this.api) {
      try {
        const response = await this.api.runtime.sendMessage({ type: ttsSpeakMessageType, text }) as TtsSpeakResult | undefined;
        // TTS-R01
        if (response?.ok && response.audioBase64) {
          return await this.playExternalAudio(response.audioBase64, response.mimeType ?? 'audio/mpeg', automatic);
        }
        if (response && !response.unavailable && response.error) {
          // TTS-R04c
          this.warning = `Voz neural externa falhou (${response.error}); usando a voz do navegador.`;
        }
      } catch {
        this.warning = 'Voz neural externa indisponível; usando a voz do navegador.';
      }
    }
    // TTS-R04c
    this.usingExternal = false;
    return this.browserTts.play(text, automatic, pageLanguage);
  }

  private playExternalAudio(base64: string, mimeType: string, automatic: boolean): Promise<TtsStartResult> {
    const audio = this.makeAudio(`data:${mimeType};base64,${base64}`);
    this.stop();
    this.activeAudio = audio;
    return new Promise((resolve) => {
      audio.onended = () => {
        if (this.activeAudio === audio) {
          this.playbackState = 'idle';
          this.activeAudio = null;
        }
      };
      audio.onerror = () => {
        if (this.activeAudio === audio) {
          this.playbackState = 'idle';
          this.activeAudio = null;
        }
      };
      audio.play().then(() => {
        this.usingExternal = true;
        this.playbackState = 'speaking';
        resolve('started');
      }).catch(() => {
        // TTS-R05: browser audio autoplay policies apply to external audio exactly like speechSynthesis.
        this.activeAudio = null;
        this.playbackState = 'idle';
        resolve(automatic ? 'blocked' : 'failed');
      });
    });
  }

  pause(): void {
    // TTS-R05
    if (this.usingExternal && this.playbackState === 'speaking') {
      this.activeAudio?.pause();
      this.playbackState = 'paused';
      return;
    }
    this.browserTts.pause();
  }

  resume(): void {
    // TTS-R05
    if (this.usingExternal && this.playbackState === 'paused' && this.activeAudio) {
      void this.activeAudio.play().then(() => {
        this.playbackState = 'speaking';
      }).catch(() => undefined);
      return;
    }
    this.browserTts.resume();
  }

  stop(): void {
    // TTS-R05
    if (this.activeAudio) {
      this.activeAudio.pause();
      this.activeAudio = null;
    }
    if (this.usingExternal) {
      this.playbackState = 'stopped';
      this.usingExternal = false;
    }
    this.browserTts.stop();
  }
}
