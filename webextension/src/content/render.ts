import {
  isBrowserBlinking,
  isBrowserWaving,
  type BrowserPet,
} from './petModel';

export interface Painter {
  ellipse(cx: number, cy: number, rx: number, ry: number, color: string): void;
  line(x1: number, y1: number, x2: number, y2: number, color: string, width: number): void;
  rect(x: number, y: number, width: number, height: number, color: string): void;
  text(text: string, x: number, y: number, color: string, size: number): void;
}

export class CanvasPainter implements Painter {
  constructor(private readonly context: CanvasRenderingContext2D) {}

  ellipse(cx: number, cy: number, rx: number, ry: number, color: string): void {
    this.context.fillStyle = color;
    this.context.beginPath();
    this.context.ellipse(cx, cy, rx, ry, 0, 0, Math.PI * 2);
    this.context.fill();
  }

  line(x1: number, y1: number, x2: number, y2: number, color: string, width: number): void {
    this.context.strokeStyle = color;
    this.context.lineWidth = width;
    this.context.lineCap = 'round';
    this.context.beginPath();
    this.context.moveTo(x1, y1);
    this.context.lineTo(x2, y2);
    this.context.stroke();
  }

  rect(x: number, y: number, width: number, height: number, color: string): void {
    this.context.fillStyle = color;
    this.context.fillRect(x, y, width, height);
  }

  text(text: string, x: number, y: number, color: string, size: number): void {
    this.context.fillStyle = color;
    this.context.font = `${size}px sans-serif`;
    this.context.fillText(text, x, y);
  }
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

export function drawBrowserPet(painter: Painter, pet: BrowserPet, scale = 1): void {
  const sx = scale;
  const dragging = pet.state === 'dragging';
  const gazeX = clamp((pet.cursorX - pet.x - 48) / 30, -2.5, 2.5);
  const gazeY = clamp((pet.cursorY - pet.y - 36) / 30, -2, 2);

  // BRW-R03b
  painter.ellipse(48 * sx, 15 * sx, 17 * sx, 5 * sx, '#f4cf58');
  painter.ellipse(24 * sx, 66 * sx, 19 * sx, 29 * sx, '#edf4ff');
  painter.ellipse(72 * sx, 66 * sx, 19 * sx, 29 * sx, '#edf4ff');
  painter.ellipse(48 * sx, 72 * sx, 24 * sx, 32 * sx, '#f7f2e8');
  painter.ellipse(48 * sx, 38 * sx, 25 * sx, 24 * sx, '#f8d7c2');

  // BRW-R03b
  if (isBrowserBlinking(pet)) {
    painter.line(39 * sx, 36 * sx, 45 * sx, 36 * sx, '#35251f', 2 * sx);
    painter.line(51 * sx, 36 * sx, 57 * sx, 36 * sx, '#35251f', 2 * sx);
  } else {
    painter.ellipse((42 + gazeX) * sx, (36 + gazeY) * sx, 3.2 * sx, 4 * sx, '#35251f');
    painter.ellipse((54 + gazeX) * sx, (36 + gazeY) * sx, 3.2 * sx, 4 * sx, '#35251f');
  }

  // BRW-R03b
  if (dragging) {
    painter.ellipse(48 * sx, 48 * sx, 5 * sx, 7 * sx, '#7f3f3f');
  } else {
    painter.line(43 * sx, 48 * sx, 53 * sx, 48 * sx, '#7f3f3f', 1.8 * sx);
  }

  // BRW-R03b
  if (isBrowserWaving(pet)) {
    painter.line(68 * sx, 66 * sx, 84 * sx, 42 * sx, '#f8d7c2', 5 * sx);
  } else {
    painter.line(68 * sx, 66 * sx, 76 * sx, 82 * sx, '#f8d7c2', 5 * sx);
  }
  painter.line(28 * sx, 66 * sx, 20 * sx, 82 * sx, '#f8d7c2', 5 * sx);

  if (pet.state === 'sleeping') {
    painter.text('z', 69 * sx, 24 * sx, '#9aa8ff', 15 * sx);
    painter.text('Z', 77 * sx, 14 * sx, '#9aa8ff', 19 * sx);
  }
}

export interface BalloonLayout {
  x: number;
  y: number;
  width: number;
  height: number;
}

export function layoutAlertBalloon(canvasWidth: number, canvasHeight: number): BalloonLayout {
  const width = Math.min(150, Math.max(96, canvasWidth - 110));
  const height = Math.min(128, Math.max(72, canvasHeight - 20));
  return {
    // BRW-R03c
    x: Math.max(0, canvasWidth - width - 8),
    y: 8,
    width,
    height,
  };
}

export function wrapAlertText(text: string, maxChars = 26): string[] {
  const words = text.split(/\s+/).filter(Boolean);
  const lines: string[] = [];
  let current = '';
  for (const word of words) {
    const next = current ? `${current} ${word}` : word;
    if (next.length > maxChars && current) {
      lines.push(current);
      current = word;
    } else {
      current = next;
    }
  }
  if (current) {
    lines.push(current);
  }
  return lines.slice(0, 6);
}

export function drawBrowserAlertScene(
  painter: Painter,
  pet: BrowserPet,
  message: string,
  canvasWidth = 260,
  canvasHeight = 200,
): void {
  drawBrowserPet(painter, pet, 0.82);
  const balloon = layoutAlertBalloon(canvasWidth, canvasHeight);

  // BRW-R03c
  painter.rect(balloon.x, balloon.y, balloon.width, balloon.height, '#fff8dc');
  painter.rect(balloon.x, balloon.y, balloon.width, 3, '#d8a82f');
  painter.line(65, 48, balloon.x + 8, balloon.y + 28, '#d8a82f', 7);
  painter.line(61, 45, 74, 53, '#b88418', 10);

  wrapAlertText(message).forEach((line, index) => {
    painter.text(line, balloon.x + 8, balloon.y + 20 + index * 16, '#3f3324', 11);
  });
}
