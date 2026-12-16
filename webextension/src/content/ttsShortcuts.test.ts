import { describe, expect, it, vi } from 'vitest';
import { attachNarrationKeyboardShortcuts, selectVoiceForLanguage } from './tts';

function voice(name: string, lang: string): SpeechSynthesisVoice {
  return { name, lang, default: false, localService: true, voiceURI: name } as SpeechSynthesisVoice;
}

function keyEvent(key: string): KeyboardEvent {
  const event = new KeyboardEvent('keydown', { key, altKey: true, shiftKey: true, bubbles: true });
  return event;
}

describe('TTS language detection', () => {
  const voices = [voice('Google US English', 'en-US'), voice('Microsoft Maria', 'pt-BR'), voice('Luciana', 'pt-BR')];

  it('BRW-R08b selects a voice matching the detected page language', () => {
    const withEnglish = [voice('Google US English', 'en-US'), voice('Microsoft Maria', 'pt-BR')];
    expect(selectVoiceForLanguage(withEnglish, 'en-US')?.name).toBe('Google US English');
    expect(selectVoiceForLanguage(withEnglish, 'pt-BR')?.name).toBe('Microsoft Maria');
  });

  it('BRW-R08b falls back to pt-BR when the page language has no matching voice', () => {
    expect(selectVoiceForLanguage(voices, 'fr-FR')?.lang).toBe('pt-BR');
    expect(selectVoiceForLanguage(voices, '')?.lang).toBe('pt-BR');
    expect(selectVoiceForLanguage(voices, 'und')?.lang).toBe('pt-BR');
  });

  it('BRW-R08b matches voices by language prefix when only a regional variant exists', () => {
    const european = [voice('Joana', 'pt-PT'), voice('Microsoft Maria', 'pt-BR')];
    expect(selectVoiceForLanguage(european, 'pt-PT')?.name).toBe('Joana');
  });
});

describe('narration keyboard shortcuts', () => {
  it('BRW-R08c toggles play pause and stops narration with keyboard shortcuts', () => {
    const handlers = { togglePlayPause: vi.fn(), stop: vi.fn() };
    const doc = document.implementation.createHTMLDocument();
    const detach = attachNarrationKeyboardShortcuts(handlers, doc);

    doc.dispatchEvent(keyEvent('p'));
    doc.dispatchEvent(keyEvent('s'));

    expect(handlers.togglePlayPause).toHaveBeenCalledTimes(1);
    expect(handlers.stop).toHaveBeenCalledTimes(1);
    detach();
  });

  it('BRW-R08c ignores shortcuts while typing in editable fields', () => {
    const handlers = { togglePlayPause: vi.fn(), stop: vi.fn() };
    const doc = document.implementation.createHTMLDocument();
    const input = doc.createElement('input');
    doc.body.appendChild(input);
    attachNarrationKeyboardShortcuts(handlers, doc);

    const event = new KeyboardEvent('keydown', { key: 'p', altKey: true, shiftKey: true, bubbles: true });
    input.dispatchEvent(event);

    expect(handlers.togglePlayPause).not.toHaveBeenCalled();
  });
});
