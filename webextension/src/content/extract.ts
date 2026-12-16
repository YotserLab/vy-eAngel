import { Readability } from '@mozilla/readability';

export interface PageExtraction {
  url: string;
  title: string;
  contentHash: string;
  text: string;
  extractedAt: string;
  language: string;
}

export const pageExtractionMessageType = 'vy-eangel.page-extracted';
const excludedSelector = 'script,style,noscript,iframe,input,textarea,select,[contenteditable]';
const maximumExtractedCharacters = 50000;

export function stableContentHash(text: string): string {
  let hash = 0x811c9dc5;
  for (let index = 0; index < text.length; index += 1) {
    hash ^= text.charCodeAt(index);
    hash = Math.imul(hash, 0x01000193);
  }
  return (hash >>> 0).toString(16).padStart(8, '0');
}

export function normalizeExtractedText(text: string): string {
  return text.replace(/\s+/g, ' ').trim().slice(0, maximumExtractedCharacters);
}

export function extractPageContent(doc: Document = document, rawUrl = doc.location.href): PageExtraction | null {
  const clone = doc.cloneNode(true) as Document;
  // BRW-R05
  clone.querySelectorAll(excludedSelector).forEach((node) => node.remove());

  const article = new Readability(clone).parse();
  const text = normalizeExtractedText(article?.textContent ?? '');
  // BRW-R05
  if (!text) {
    return null;
  }

  return {
    url: rawUrl,
    title: (article?.title || doc.title || rawUrl).trim(),
    contentHash: stableContentHash(text),
    text,
    extractedAt: new Date().toISOString(),
    language: doc.documentElement.lang || 'und',
  };
}

export function startAutomaticPageExtraction(
  sendExtraction: (extraction: PageExtraction) => void,
  doc: Document = document,
): () => void {
  let sent = false;
  const attempt = (): void => {
    // BRW-R06a
    if (sent || doc.visibilityState !== 'visible') {
      return;
    }
    const extraction = extractPageContent(doc);
    if (!extraction) {
      return;
    }
    sent = true;
    sendExtraction(extraction);
  };

  const onVisibilityChange = (): void => {
    // BRW-R06a
    if (doc.visibilityState === 'visible') {
      attempt();
    }
  };

  attempt();
  doc.addEventListener('visibilitychange', onVisibilityChange);
  return () => doc.removeEventListener('visibilitychange', onVisibilityChange);
}
