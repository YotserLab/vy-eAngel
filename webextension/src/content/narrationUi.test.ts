import { describe, expect, it, vi } from 'vitest';
import { NarrationControls } from './narrationUi';
import { defaultTtsSettings } from './tts';

function makeControls() {
  const container = document.createElement('div');
  const callbacks = {
    onListen: vi.fn(),
    onPause: vi.fn(),
    onResume: vi.fn(),
    onStop: vi.fn(),
    onSettingsChange: vi.fn(),
  };
  const controls = new NarrationControls(container, callbacks, defaultTtsSettings);
  return { container, callbacks, controls };
}

describe('narration controls', () => {
  it('BRW-R08 exposes play pause resume stop and configurable voice controls as labelled native controls', () => {
    const { container } = makeControls();

    expect(container.querySelector('button[aria-label="Ouvir resumo"]')).not.toBeNull();
    expect(container.querySelector('button[aria-label="Pausar"]')).not.toBeNull();
    expect(container.querySelector('button[aria-label="Continuar"]')).not.toBeNull();
    expect(container.querySelector('button[aria-label="Parar"]')).not.toBeNull();
    expect(container.querySelector('select')).not.toBeNull();
    expect(container.querySelectorAll('input[type="range"]')).toHaveLength(3);
    expect(container.textContent).toContain('Voz');
    expect(container.textContent).toContain('Velocidade');
  });

  it('BRW-R15c renders summary as text and uses high contrast native keyboard-accessible controls', () => {
    const { container, controls } = makeControls();

    controls.showSummary('<img src=x onerror=alert(1)> Texto do resumo');

    expect(controls.element.style.background).toBe('rgb(23, 32, 42)');
    expect(controls.element.style.color).toBe('rgb(255, 255, 255)');
    expect(controls.element.innerHTML).not.toContain('<img');
    expect(controls.element.textContent).toContain('<img src=x onerror=alert(1)>');
    expect(container.querySelector('button')).toBeInstanceOf(HTMLButtonElement);
  });

  it('BRW-R09 shows an explicit listen action when automatic narration is blocked', () => {
    const { container, controls } = makeControls();

    controls.showListenAction();

    const listen = container.querySelector('button[aria-label="Ouvir resumo"]');
    expect(controls.element.hidden).toBe(false);
    expect(listen?.textContent).toBe('Ouvir resumo');
    expect(controls.element.textContent).toContain('gesto do usuário');
  });

  it('BRW-R08 emits voice rate pitch and volume changes', () => {
    const { container, callbacks, controls } = makeControls();
    controls.setVoices([{ name: 'Maria', lang: 'pt-BR', default: false, localService: true, voiceURI: 'Maria' } as SpeechSynthesisVoice]);
    const select = container.querySelector('select');
    const rate = container.querySelectorAll('input[type="range"]')[0] as HTMLInputElement;
    if (!select) {
      throw new Error('missing voice select');
    }

    select.value = 'Maria';
    select.dispatchEvent(new Event('change'));
    rate.value = '1.5';
    rate.dispatchEvent(new Event('change'));

    expect(callbacks.onSettingsChange).toHaveBeenCalled();
    expect(callbacks.onSettingsChange.mock.lastCall?.[0]).toMatchObject({ voiceName: 'Maria', rate: 1.5 });
  });
});
