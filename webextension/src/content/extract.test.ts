import { describe, expect, it, vi } from 'vitest';
import { extractPageContent, stableContentHash, startAutomaticPageExtraction } from './extract';

function setDocument(html: string): void {
  document.documentElement.innerHTML = html;
}

const readableHtml = `
<head><title>Artigo de teste</title></head>
<body>
  <article>
    <h1>Artigo de teste</h1>
    <p>Este é um artigo suficientemente longo para que a extração principal seja identificada pela biblioteca.</p>
    <p>Ele contém várias frases informativas sobre acessibilidade, leitura de páginas e resumo automático para usuários.</p>
    <p>O conteúdo principal precisa aparecer no texto extraído para que o resumo local funcione corretamente.</p>
    <input value="segredo-de-formulario">
    <textarea>texto de formulario</textarea>
    <script>window.secret = true</script>
    <style>.hidden{color:red}</style>
    <iframe src="https://example.com"></iframe>
    <div contenteditable>conteudo editavel</div>
  </article>
</body>`;

describe('page extraction', () => {
  it('BRW-R05 extracts readable article text and excludes scripts styles inputs frames and editable content', () => {
    setDocument(readableHtml);

    const extraction = extractPageContent(document, 'https://example.com/article');

    expect(extraction).not.toBeNull();
    expect(extraction?.text).toContain('acessibilidade');
    expect(extraction?.text).not.toContain('segredo-de-formulario');
    expect(extraction?.text).not.toContain('texto de formulario');
    expect(extraction?.text).not.toContain('window.secret');
    expect(extraction?.text).not.toContain('conteudo editavel');
  });

  it('BRW-R05 returns null when there is no readable article content', () => {
    setDocument('<head><title>Vazio</title></head><body><main></main></body>');

    expect(extractPageContent(document, 'https://example.com/empty')).toBeNull();
  });

  it('BRW-R06 produces a stable content hash for identical text', () => {
    expect(stableContentHash('conteúdo')).toBe(stableContentHash('conteúdo'));
    expect(stableContentHash('conteúdo')).not.toBe(stableContentHash('alterado'));
  });

  it('BRW-R06a defers automatic extraction while hidden and sends when the page becomes visible', () => {
    setDocument(readableHtml);
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' });
    const send = vi.fn();

    const stop = startAutomaticPageExtraction(send, document);
    expect(send).not.toHaveBeenCalled();

    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' });
    document.dispatchEvent(new Event('visibilitychange'));

    expect(send).toHaveBeenCalledTimes(1);
    expect(send.mock.calls[0][0].text).toContain('acessibilidade');
    stop();
  });
});
