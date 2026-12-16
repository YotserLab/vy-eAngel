import { describe, expect, it } from 'vitest';
import { BrowserTtsController, normalizeTtsSettings, type SpeechEngineLike, type UtteranceLike } from './tts';

function voice(name: string, lang = 'pt-BR'): SpeechSynthesisVoice {
  return { name, lang, default: false, localService: true, voiceURI: name } as SpeechSynthesisVoice;
}

function fakeEngine() {
  const state: SpeechEngineLike & { utterance: UtteranceLike | null; cancelCalls: number; pauseCalls: number; resumeCalls: number } = {
    speaking: false,
    paused: false,
    utterance: null as UtteranceLike | null,
    cancelCalls: 0,
    pauseCalls: 0,
    resumeCalls: 0,
    speak(utterance: UtteranceLike) {
      state.utterance = utterance;
      state.speaking = true;
    },
    cancel() {
      state.cancelCalls += 1;
      state.speaking = false;
    },
    pause() {
      state.pauseCalls += 1;
      state.paused = true;
    },
    resume() {
      state.resumeCalls += 1;
      state.paused = false;
    },
    getVoices() {
      return [voice('Maria'), voice('Daniel')];
    },
  };
  return state;
}

function utteranceFactory(text: string): UtteranceLike {
  return {
    text,
    voice: null,
    rate: 1,
    pitch: 1,
    volume: 1,
    onstart: null,
    onend: null,
    onerror: null,
  };
}

describe('browser TTS controller', () => {
  it('BRW-R08a plays speech with configurable voice rate pitch and volume', async () => {
    const engine = fakeEngine();
    const controller = new BrowserTtsController(engine, {
      voiceName: 'Maria',
      rate: 1.4,
      pitch: 0.8,
      volume: 0.6,
    }, utteranceFactory);

    const pending = controller.play('Resumo de teste', false);
    engine.utterance?.onstart?.();

    await expect(pending).resolves.toBe('started');
    expect(engine.utterance?.voice?.name).toBe('Maria');
    expect(engine.utterance?.rate).toBe(1.4);
    expect(engine.utterance?.pitch).toBe(0.8);
    expect(engine.utterance?.volume).toBe(0.6);
  });

  it('BRW-R08 supports pause resume and stop controls', async () => {
    const engine = fakeEngine();
    const controller = new BrowserTtsController(engine, normalizeTtsSettings({}), utteranceFactory);
    const pending = controller.play('Resumo', false);
    engine.utterance?.onstart?.();
    await pending;

    controller.pause();
    expect(controller.state).toBe('paused');
    expect(engine.pauseCalls).toBe(1);

    controller.resume();
    expect(controller.state).toBe('speaking');
    expect(engine.resumeCalls).toBe(1);

    controller.stop();
    expect(controller.state).toBe('stopped');
    expect(engine.cancelCalls).toBeGreaterThan(0);
  });

  it('BRW-R08 clamps invalid speech settings to safe browser ranges', () => {
    expect(normalizeTtsSettings({ rate: 99, pitch: -2, volume: 4, voiceName: '' })).toEqual({
      voiceName: null,
      rate: 2,
      pitch: 0,
      volume: 1,
    });
  });

  it('BRW-R09 reports blocked automatic narration when the browser rejects speech without a gesture', async () => {
    const engine = fakeEngine();
    const controller = new BrowserTtsController(engine, normalizeTtsSettings({}), utteranceFactory);

    const pending = controller.play('Resumo', true);
    engine.utterance?.onerror?.({ error: 'not-allowed' });

    await expect(pending).resolves.toBe('blocked');
    expect(controller.state).toBe('idle');
  });

  it('BRW-R09 reports unavailable when browser speechSynthesis does not exist', async () => {
    const controller = new BrowserTtsController(null, normalizeTtsSettings({}), utteranceFactory);

    await expect(controller.play('Resumo', true)).resolves.toBe('unavailable');
  });
});
