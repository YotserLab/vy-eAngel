import { describe, expect, it } from 'vitest';
import {
  createBrowserPet,
  dragBrowserPetTo,
  isBrowserBlinking,
  releaseBrowserPet,
  setBrowserCursor,
  startBrowserDrag,
  triggerBrowserWave,
  updateBrowserPet,
  type BrowserPet,
} from './petModel';

const viewport = { width: 800, height: 600 };
const fixedRandom = () => 0.5;

function advance(pet: BrowserPet, count: number): void {
  for (let index = 0; index < count; index += 1) {
    updateBrowserPet(pet, viewport, fixedRandom);
  }
}

describe('browser pet model', () => {
  it('BRW-R03 BRW-R03a keeps flying falling walking sleeping and dragging inside viewport bounds', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    advance(pet, 1200);
    expect(['flying', 'falling', 'walking', 'sleeping']).toContain(pet.state);
    expect(pet.x).toBeGreaterThanOrEqual(0);
    expect(pet.y).toBeGreaterThanOrEqual(0);
    expect(pet.x).toBeLessThanOrEqual(viewport.width - pet.width);
    expect(pet.y).toBeLessThanOrEqual(viewport.height - pet.height);
  });

  it('BRW-R03a resumes falling when released above the floor and walking at the floor', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    startBrowserDrag(pet);
    dragBrowserPetTo(pet, viewport, 400, 100);
    releaseBrowserPet(pet, viewport, fixedRandom);
    expect(pet.state).toBe('falling');

    advance(pet, 200);
    expect(pet.state).toBe('walking');

    startBrowserDrag(pet);
    dragBrowserPetTo(pet, viewport, 400, viewport.height - pet.height / 2);
    releaseBrowserPet(pet, viewport, fixedRandom);
    expect(pet.state).toBe('walking');
  });

  it('BRW-R03a clamps dragged positions to the viewport', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    startBrowserDrag(pet);
    dragBrowserPetTo(pet, viewport, -500, 5000);

    expect(pet.x).toBe(0);
    expect(pet.y).toBe(viewport.height - pet.height);
  });

  it('BRW-R03b blinks after the deterministic blink interval', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    pet.nextBlinkAt = 3;

    advance(pet, 3);

    expect(isBrowserBlinking(pet)).toBe(true);
  });

  it('BRW-R03b waves for a bounded reaction after a short click', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    triggerBrowserWave(pet);

    expect(pet.waveUntil).toBe(pet.tick + 36);
  });

  it('BRW-R03b records cursor position for gaze rendering', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    setBrowserCursor(pet, 10, 20);

    expect(pet.cursorX).toBe(10);
    expect(pet.cursorY).toBe(20);
  });

  it('BRW-R03b exposes a surprised dragging state while dragged', () => {
    const pet = createBrowserPet(viewport, fixedRandom);
    startBrowserDrag(pet);

    expect(pet.state).toBe('dragging');
  });
});
