import { describe, expect, it, vi } from 'vitest';
import type { BrowserApi } from '../lib/browserApi';
import { HybridTtsController, type AudioElementLike } from './externalTts';
import { BrowserTtsController, type SpeechEngineLike, type UtteranceLike } from './tts';
import { ttsSpeakMessageType } from '../lib/protocol';

function engineMock() {
  const engine: SpeechEngineLike = {
    speaking: false,
    paused: false,
    speak(utterance: UtteranceLike) {
      queueMicrotask(() => {
        utterance.onstart?.();
      });
    },
    cancel() {},
    pause() {},
    resume() {},
    getVoices() { return []; },
  };
  return engine;
}

function utteranceFactory() {
  return (text: string): UtteranceLike => ({
    text, voice: null, rate: 1, pitch: 1, volume: 1, onstart: null, onend: null, onerror: null,
  });
}

function apiMock(response: unknown): BrowserApi {
  return {
    storage: {
      local: { async get() { return {}; }, async set() {}, async remove() {} },
      sync: { async get() { return {}; }, async set() {}, async remove() {} },
    },
    runtime: {
      sendMessage: vi.fn(async () => response),
      onMessage: { addListener() {} },
    },
    tabs: { async query() { return []; }, async sendMessage() { return undefined; } },
  } as unknown as BrowserApi;
}

function audioMock() {
  const audio: AudioElementLike = {
    src: '',
    paused: true,
    onended: null,
    onerror: null,
    play: vi.fn(async () => { audio.paused = false; }),
    pause: vi.fn(() => { audio.paused = true; }),
  };
  return audio;
}

function hybrid(response: unknown) {
  const browserTts = new BrowserTtsController(engineMock(), undefined as never, utteranceFactory());
  const audio = audioMock();
  const controller = new HybridTtsController(apiMock(response), browserTts, (src) => { audio.src = src; return audio; });
  return { controller, audio, browserTts };
}

describe('hybrid external TTS controller', () => {
  it('TTS-R05 plays external audio when the service returns audio and keeps pause resume stop working', async () => {
    const { controller, audio } = hybrid({ ok: true, audioBase64: 'QUJD', mimeType: 'audio/mpeg' });

    const result = await controller.play('Texto narrado', false);
    expect(result).toBe('started');
    expect(controller.state).toBe('speaking');
    expect(audio.src).toBe('data:audio/mpeg;base64,QUJD');

    controller.pause();
    expect(controller.state).toBe('paused');
    controller.resume();
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(controller.state).toBe('speaking');
    controller.stop();
    expect(controller.state).toBe('stopped');
  });

  it('TTS-R01 uses browser speechSynthesis when external TTS is unavailable or unconfigured', async () => {
    const { controller } = hybrid({ ok: false, unavailable: true });
    const result = await controller.play('Texto', false);
    expect(result).toBe('started');
    expect(controller.lastWarning).toBeNull();
  });

  it('TTS-R04c falls back to browser speechSynthesis with a non-sensitive warning when the service fails', async () => {
    const { controller } = hybrid({ ok: false, error: 'o serviço de voz rejeitou a configuração ou a chave' });
    const result = await controller.play('Texto', false);
    expect(result).toBe('started');
    expect(controller.lastWarning).toContain('voz do navegador');
    expect(controller.lastWarning).not.toContain('proxy-secret-key');
  });

  it('TTS-R05 reports blocked when browser autoplay policy rejects external audio without a gesture', async () => {
    const browserTts = new BrowserTtsController(engineMock(), undefined as never, utteranceFactory());
    const audio = audioMock();
    audio.play = vi.fn(async () => { throw new DOMException('blocked', 'NotAllowedError'); });
    const controller = new HybridTtsController(apiMock({ ok: true, audioBase64: 'QUJD', mimeType: 'audio/mpeg' }), browserTts, (src) => { audio.src = src; return audio; });

    expect(await controller.play('Texto', true)).toBe('blocked');
  });

  it('TTS-R05 requests audio through the extension background message channel', async () => {
    const api = apiMock({ ok: true, audioBase64: 'QUJD', mimeType: 'audio/mpeg' });
    const browserTts = new BrowserTtsController(engineMock(), undefined as never, utteranceFactory());
    const controller = new HybridTtsController(api, browserTts, (src) => { const audio = audioMock(); audio.src = src; return audio; });
    await controller.play('Texto narrado', false);

    expect(api.runtime.sendMessage).toHaveBeenCalledWith({ type: ttsSpeakMessageType, text: 'Texto narrado' });
  });
});
