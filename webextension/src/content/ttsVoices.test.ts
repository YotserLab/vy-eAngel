import { afterEach, describe, expect, it, vi } from 'vitest';
import { onVoicesChanged, selectVoiceForLanguage } from './tts';

function voice(name: string, lang: string, localService = true): SpeechSynthesisVoice {
  return { name, lang, default: false, localService, voiceURI: name } as SpeechSynthesisVoice;
}

describe('voice quality preference', () => {
  it('BRW-R08b prefers natural Google or Microsoft voices over robotic system voices for the same language', () => {
    const voices = [
      voice('espeak-ng portuguese', 'pt-BR', true),
      voice('Google português do Brasil', 'pt-BR', false),
    ];
    expect(selectVoiceForLanguage(voices, 'pt-BR')?.name).toBe('Google português do Brasil');
  });

  it('BRW-R08b still falls back to a robotic pt-BR voice when no natural voice exists', () => {
    const voices = [voice('espeak-ng portuguese', 'pt-BR', true)];
    expect(selectVoiceForLanguage(voices, 'fr-FR')?.name).toBe('espeak-ng portuguese');
  });
});

describe('asynchronous voice loading', () => {
  afterEach(() => {
    delete (window as { speechSynthesis?: unknown }).speechSynthesis;
  });

  it('BRW-R08b refreshes the voice list when the browser fires voiceschanged', () => {
    const target = new EventTarget();
    Object.defineProperty(window, 'speechSynthesis', { value: target, configurable: true, writable: true });
    const callback = vi.fn();
    const detach = onVoicesChanged(callback);

    target.dispatchEvent(new Event('voiceschanged'));
    expect(callback).toHaveBeenCalledTimes(1);

    detach();
    target.dispatchEvent(new Event('voiceschanged'));
    expect(callback).toHaveBeenCalledTimes(1);
  });

  it('BRW-R08b is a no-op when speechSynthesis does not exist', () => {
    expect(() => onVoicesChanged(() => {})).not.toThrow();
  });
});
