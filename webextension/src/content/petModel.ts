// BRW-R03: pure browser viewport adaptation of the companion movement and reaction model.
export type BrowserPetState = 'flying' | 'falling' | 'walking' | 'sleeping' | 'dragging';

export interface ViewportSize {
  width: number;
  height: number;
}

export interface BrowserPet {
  x: number;
  y: number;
  vx: number;
  vy: number;
  state: BrowserPetState;
  tick: number;
  stateTicks: number;
  facing: 1 | -1;
  width: number;
  height: number;
  stateDuration: number;
  nextBlinkAt: number;
  blinkUntil: number;
  waveUntil: number;
  cursorX: number;
  cursorY: number;
}

export type RandomSource = () => number;

const flyingSpeed = 0.85;
const walkingSpeed = 0.45;
const gravity = 0.28;

function randomInt(random: RandomSource, min: number, max: number): number {
  return Math.floor(min + random() * (max - min + 1));
}

function maxX(viewport: ViewportSize, pet: BrowserPet): number {
  return Math.max(0, viewport.width - pet.width);
}

function maxY(viewport: ViewportSize, pet: BrowserPet): number {
  return Math.max(0, viewport.height - pet.height);
}

function clampToViewport(pet: BrowserPet, viewport: ViewportSize): void {
  // BRW-R03a
  pet.x = Math.min(Math.max(pet.x, 0), maxX(viewport, pet));
  pet.y = Math.min(Math.max(pet.y, 0), maxY(viewport, pet));
}

function enterState(pet: BrowserPet, state: BrowserPetState, random: RandomSource): void {
  pet.state = state;
  pet.stateTicks = 0;
  // BRW-R03a
  if (state === 'flying') {
    pet.stateDuration = randomInt(random, 240, 480);
    pet.vx = flyingSpeed * pet.facing;
    pet.vy = 0;
  } else if (state === 'walking') {
    pet.stateDuration = randomInt(random, 140, 320);
    pet.vx = walkingSpeed * pet.facing;
    pet.vy = 0;
  } else if (state === 'sleeping') {
    pet.stateDuration = randomInt(random, 180, 360);
    pet.vx = 0;
    pet.vy = 0;
  } else if (state === 'falling') {
    pet.stateDuration = 0;
    pet.vx = 0;
    pet.vy = Math.max(0.5, pet.vy);
  }
}

export function createBrowserPet(viewport: ViewportSize, random: RandomSource = Math.random): BrowserPet {
  const pet: BrowserPet = {
    x: Math.max(0, viewport.width / 2 - 48),
    y: Math.max(0, viewport.height / 3),
    vx: flyingSpeed,
    vy: 0,
    state: 'flying',
    tick: 0,
    stateTicks: 0,
    facing: 1,
    width: 96,
    height: 112,
    stateDuration: randomInt(random, 240, 480),
    nextBlinkAt: randomInt(random, 180, 600),
    blinkUntil: 0,
    waveUntil: 0,
    cursorX: viewport.width / 2,
    cursorY: viewport.height / 2,
  };
  clampToViewport(pet, viewport);
  return pet;
}

function updateBlink(pet: BrowserPet, random: RandomSource): void {
  // BRW-R03b
  if (pet.tick >= pet.nextBlinkAt) {
    pet.blinkUntil = pet.tick + 8;
    pet.nextBlinkAt = pet.tick + randomInt(random, 180, 600);
  }
}

export function updateBrowserPet(pet: BrowserPet, viewport: ViewportSize, random: RandomSource = Math.random): void {
  pet.tick += 1;
  pet.stateTicks += 1;
  updateBlink(pet, random);

  // BRW-R03a
  if (pet.state === 'dragging') {
    clampToViewport(pet, viewport);
    return;
  }

  // BRW-R03a
  if (pet.state === 'flying') {
    pet.x += pet.vx;
    pet.y += Math.sin(pet.tick / 28) * 0.7;
    if ((pet.x <= 0 && pet.facing < 0) || (pet.x >= maxX(viewport, pet) && pet.facing > 0)) {
      pet.facing = pet.facing === 1 ? -1 : 1;
      pet.vx = flyingSpeed * pet.facing;
    }
    if (pet.stateTicks >= pet.stateDuration) {
      enterState(pet, 'falling', random);
    }
  } else if (pet.state === 'falling') {
    pet.vy += gravity;
    pet.y += pet.vy;
    if (pet.y >= maxY(viewport, pet)) {
      enterState(pet, 'walking', random);
    }
  } else if (pet.state === 'walking') {
    pet.x += pet.vx;
    if ((pet.x <= 0 && pet.facing < 0) || (pet.x >= maxX(viewport, pet) && pet.facing > 0)) {
      pet.facing = pet.facing === 1 ? -1 : 1;
      pet.vx = walkingSpeed * pet.facing;
    }
    if (pet.stateTicks >= pet.stateDuration) {
      enterState(pet, random() < 0.5 ? 'sleeping' : 'flying', random);
    }
  } else if (pet.state === 'sleeping' && pet.stateTicks >= pet.stateDuration) {
    enterState(pet, 'flying', random);
  }

  clampToViewport(pet, viewport);
}

export function startBrowserDrag(pet: BrowserPet): void {
  // BRW-R03a
  pet.state = 'dragging';
  pet.stateTicks = 0;
  pet.vx = 0;
  pet.vy = 0;
}

export function dragBrowserPetTo(pet: BrowserPet, viewport: ViewportSize, pointerX: number, pointerY: number): void {
  // BRW-R03a
  pet.x = pointerX - pet.width / 2;
  pet.y = pointerY - pet.height / 2;
  clampToViewport(pet, viewport);
}

export function releaseBrowserPet(pet: BrowserPet, viewport: ViewportSize, random: RandomSource = Math.random): void {
  // BRW-R03a
  enterState(pet, pet.y < maxY(viewport, pet) ? 'falling' : 'walking', random);
}

export function triggerBrowserWave(pet: BrowserPet): void {
  // BRW-R03b
  pet.waveUntil = pet.tick + 36;
}

export function setBrowserCursor(pet: BrowserPet, x: number, y: number): void {
  // BRW-R03b
  pet.cursorX = x;
  pet.cursorY = y;
}

export function isBrowserBlinking(pet: BrowserPet): boolean {
  return pet.blinkUntil > 0 && pet.tick <= pet.blinkUntil;
}

export function isBrowserWaving(pet: BrowserPet): boolean {
  return pet.waveUntil > 0 && pet.tick <= pet.waveUntil;
}
