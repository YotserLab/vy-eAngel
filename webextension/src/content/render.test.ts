import { describe, expect, it } from 'vitest';
import { createBrowserPet, setBrowserCursor, startBrowserDrag, triggerBrowserWave } from './petModel';
import { drawBrowserAlertScene, drawBrowserPet, layoutAlertBalloon, wrapAlertText, type Painter } from './render';

interface Op {
  method: string;
  args: number[];
  color?: string;
  text?: string;
}

function recordingPainter(): { painter: Painter; ops: Op[] } {
  const ops: Op[] = [];
  return {
    ops,
    painter: {
      ellipse: (cx, cy, rx, ry, color) => ops.push({ method: 'ellipse', args: [cx, cy, rx, ry], color }),
      line: (x1, y1, x2, y2, color, width) => ops.push({ method: 'line', args: [x1, y1, x2, y2, width], color }),
      rect: (x, y, width, height, color) => ops.push({ method: 'rect', args: [x, y, width, height], color }),
      text: (text, x, y, color, size) => ops.push({ method: 'text', args: [x, y, size], color, text }),
    },
  };
}

describe('browser pet renderer', () => {
  it('BRW-R03b shifts pupils toward the cursor for gaze rendering', () => {
    const pet = createBrowserPet({ width: 800, height: 600 }, () => 0.5);
    const left = recordingPainter();
    setBrowserCursor(pet, 0, 0);
    drawBrowserPet(left.painter, pet);

    const right = recordingPainter();
    setBrowserCursor(pet, 800, 600);
    drawBrowserPet(right.painter, pet);

    const leftPupil = left.ops.filter((op) => op.method === 'ellipse' && op.color === '#35251f')[0];
    const rightPupil = right.ops.filter((op) => op.method === 'ellipse' && op.color === '#35251f')[0];
    expect(rightPupil.args[0]).toBeGreaterThan(leftPupil.args[0]);
  });

  it('BRW-R03b renders a raised arm while the wave reaction is active', () => {
    const pet = createBrowserPet({ width: 800, height: 600 }, () => 0.5);
    triggerBrowserWave(pet);
    const { painter, ops } = recordingPainter();

    drawBrowserPet(painter, pet);

    expect(ops.some((op) => op.method === 'line' && op.args[1] === 66 && op.args[3] === 42)).toBe(true);
  });

  it('BRW-R03b renders a surprised mouth while dragging', () => {
    const pet = createBrowserPet({ width: 800, height: 600 }, () => 0.5);
    startBrowserDrag(pet);
    const { painter, ops } = recordingPainter();

    drawBrowserPet(painter, pet);

    expect(ops.some((op) => op.method === 'ellipse' && op.color === '#7f3f3f')).toBe(true);
  });

  it('BRW-R03c keeps the biblical balloon inside the alert canvas and renders the trumpet', () => {
    const pet = createBrowserPet({ width: 800, height: 600 }, () => 0.5);
    const { painter, ops } = recordingPainter();

    drawBrowserAlertScene(painter, pet, 'Vigiai e orai, para que não entreis em tentação.', 260, 200);

    const layout = layoutAlertBalloon(260, 200);
    expect(layout.x).toBeGreaterThanOrEqual(0);
    expect(layout.y).toBeGreaterThanOrEqual(0);
    expect(layout.x + layout.width).toBeLessThanOrEqual(260);
    expect(layout.y + layout.height).toBeLessThanOrEqual(200);
    expect(ops.some((op) => op.method === 'line' && op.color === '#b88418')).toBe(true);
    expect(ops.some((op) => op.method === 'text' && op.text?.includes('Vigiai'))).toBe(true);
  });

  it('BRW-R03c wraps long balloon text into bounded lines', () => {
    const lines = wrapAlertText('uma mensagem bastante longa com várias palavras para verificar a paginação visual', 20);

    expect(lines.length).toBeGreaterThan(1);
    expect(lines.every((line) => line.length <= 24)).toBe(true);
  });
});
