import { describe, expect, it, vi } from 'vitest';
import { NarrationControls } from './narrationUi';
import { defaultTtsSettings } from './tts';

function makeControls() {
  const container = document.createElement('div');
  const callbacks = {
    onListen: vi.fn(), onPause: vi.fn(), onResume: vi.fn(), onStop: vi.fn(), onSettingsChange: vi.fn(),
  };
  const controls = new NarrationControls(container, callbacks, defaultTtsSettings);
  return { container, callbacks, controls };
}

describe('narration panel visibility controls', () => {
  it('BRW-R08d close button hides the panel without stopping playback', () => {
    const { callbacks, controls } = makeControls();
    controls.showSummary('Resumo de teste');

    controls.element.querySelector<HTMLButtonElement>('button[aria-label="Fechar painel"]')!.click();

    expect(controls.element.hidden).toBe(true);
    expect(controls.showElement.hidden).toBe(false);
    expect(callbacks.onStop).not.toHaveBeenCalled();
  });

  it('BRW-R08d show button reopens the hidden panel', () => {
    const { controls } = makeControls();
    controls.showSummary('Resumo de teste');
    controls.closePanel();

    controls.showElement.click();

    expect(controls.element.hidden).toBe(false);
    expect(controls.showElement.hidden).toBe(true);
  });
});
