import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { createOverlay } from './overlay';

describe('browser extension scaffold', () => {
  it('BRW-R01 chrome and firefox manifests use Manifest V3 with the same content entry', () => {
    const chrome = JSON.parse(readFileSync('manifest.chrome.json', 'utf8'));
    const firefox = JSON.parse(readFileSync('manifest.firefox.json', 'utf8'));

    expect(chrome.manifest_version).toBe(3);
    expect(firefox.manifest_version).toBe(3);
    expect(chrome.content_scripts[0].js).toEqual(['content/overlay.js']);
    expect(firefox.content_scripts[0].js).toEqual(['content/overlay.js']);
    expect(chrome.host_permissions).toEqual(['http://*/*', 'https://*/*']);
    expect(firefox.host_permissions).toEqual(['http://*/*', 'https://*/*']);
  });

  it('BRW-R02 creates an isolated fixed shadow DOM canvas without changing page content', () => {
    document.body.innerHTML = '<article id="page-content">Conteúdo original</article>';
    const original = document.getElementById('page-content')?.outerHTML;

    const overlay = createOverlay(document);

    expect(overlay.host.style.position).toBe('fixed');
    expect(overlay.host.style.pointerEvents).toBe('none');
    expect(overlay.shadow).toBeInstanceOf(ShadowRoot);
    expect(overlay.canvas.style.pointerEvents).toBe('auto');
    expect(document.getElementById('page-content')?.outerHTML).toBe(original);
  });

  it('BRW-R02 reuses the overlay host instead of duplicating page elements', () => {
    document.body.innerHTML = '';
    const first = createOverlay(document);
    const second = createOverlay(document);

    expect(second.host).toBe(first.host);
    expect(document.querySelectorAll('#vy-eangel-overlay-host')).toHaveLength(1);
  });
});

describe('browser injection and interaction', () => {
  it('BRW-R04 allows normal http and https pages but rejects restricted schemes', async () => {
    const { isInjectablePageUrl } = await import('./overlay');

    expect(isInjectablePageUrl('https://example.com/article')).toBe(true);
    expect(isInjectablePageUrl('http://example.com/article')).toBe(true);
    expect(isInjectablePageUrl('chrome://extensions')).toBe(false);
    expect(isInjectablePageUrl('about:blank')).toBe(false);
    expect(isInjectablePageUrl('file:///tmp/page.html')).toBe(false);
  });

  it('BRW-R04 disables injection for user-blocked origins', async () => {
    const { isPetInjectionAllowed } = await import('./overlay');

    expect(isPetInjectionAllowed('https://blocked.example/post', {
      'https://blocked.example': { petEnabled: false },
    })).toBe(false);
    expect(isPetInjectionAllowed('https://allowed.example/post', {
      'https://blocked.example': { petEnabled: false },
    })).toBe(true);
  });

  it('BRW-R03b triggers the wave reaction after a short click on the canvas', async () => {
    const { BrowserPetOverlayController, createOverlay } = await import('./overlay');
    document.body.innerHTML = '';
    const controller = new BrowserPetOverlayController(createOverlay(document), () => 0.5, () => ({ width: 800, height: 600 }));

    controller.overlay.canvas.dispatchEvent(new MouseEvent('pointerdown', { clientX: 100, clientY: 100, bubbles: true }));
    controller.overlay.canvas.dispatchEvent(new MouseEvent('pointerup', { clientX: 100, clientY: 100, bubbles: true }));

    expect(controller.pet.waveUntil).toBeGreaterThan(controller.pet.tick);
    controller.destroy();
  });

  it('BRW-R03a dragging the canvas moves the pet and release resumes movement', async () => {
    const { BrowserPetOverlayController, createOverlay } = await import('./overlay');
    document.body.innerHTML = '';
    const controller = new BrowserPetOverlayController(createOverlay(document), () => 0.5, () => ({ width: 800, height: 600 }));

    controller.overlay.canvas.dispatchEvent(new MouseEvent('pointerdown', { clientX: 100, clientY: 100, bubbles: true }));
    controller.overlay.canvas.dispatchEvent(new MouseEvent('pointermove', { clientX: 140, clientY: 130, bubbles: true }));
    expect(controller.pet.state).toBe('dragging');
    controller.overlay.canvas.dispatchEvent(new MouseEvent('pointerup', { clientX: 140, clientY: 130, bubbles: true }));

    expect(controller.pet.state).toBe('falling');
    controller.destroy();
  });
});
