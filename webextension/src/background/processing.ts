import type { BrowserApi, StorageAreaApi } from '../lib/browserApi';
import type { PageExtraction } from '../content/extract';
import { summarizeLocal } from '../content/localSummary';
import type { AiSummarizer } from './summaryPipeline';

export interface StoredPageSummary {
  url: string;
  contentHash: string;
  mode: 'local' | 'ai';
  summary: string;
  takeaways: string[];
  createdAt: string;
}

export interface ProcessingOutcome {
  status: 'processed' | 'duplicate' | 'invalid';
  summary?: StoredPageSummary;
  warning: string | null;
}

type SummaryCache = Record<string, StoredPageSummary>;

const cacheStorageKey = 'pageSummaryCache';
const maximumExtractionCharacters = 50000;

function cacheKey(url: string, contentHash: string): string {
  return `${url}#${contentHash}`;
}

function validExtraction(extraction: PageExtraction): boolean {
  // BRW-R05
  return typeof extraction.url === 'string'
    && /^https?:\/\//.test(extraction.url)
    && typeof extraction.contentHash === 'string'
    && extraction.contentHash.length > 0
    && typeof extraction.text === 'string'
    && extraction.text.length > 0
    && extraction.text.length <= maximumExtractionCharacters;
}

async function readCache(storage: StorageAreaApi): Promise<SummaryCache> {
  const stored = await storage.get(cacheStorageKey);
  const value = stored[cacheStorageKey];
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? value as SummaryCache : {};
}

export class AutomaticAiConcurrencyLimiter {
  private active = false;

  async run<T>(operation: () => Promise<T>): Promise<T | null> {
    // BRW-R06b
    if (this.active) {
      return null;
    }
    this.active = true;
    try {
      return await operation();
    } finally {
      this.active = false;
    }
  }
}

// BRW-R06: processing coordination is idempotent per URL plus content hash.
export class PageProcessingService {
  private readonly inflight = new Set<string>();
  readonly aiLimiter = new AutomaticAiConcurrencyLimiter();

  constructor(private readonly storage: StorageAreaApi, private readonly aiSummarizer: AiSummarizer | null = null) {}

  async handleExtraction(extraction: PageExtraction): Promise<ProcessingOutcome> {
    if (!validExtraction(extraction)) {
      return { status: 'invalid', warning: null };
    }

    const key = cacheKey(extraction.url, extraction.contentHash);
    // BRW-R06b
    if (this.inflight.has(key)) {
      return { status: 'duplicate', warning: null };
    }

    const cache = await readCache(this.storage);
    // BRW-R06b
    if (cache[key]) {
      return { status: 'duplicate', summary: cache[key], warning: null };
    }

    this.inflight.add(key);
    try {
      const local = summarizeLocal(extraction.text);
      let mode: StoredPageSummary['mode'] = 'local';
      let summaryText = local.text;
      let takeaways: string[] = [];
      let warning: string | null = null;

      if (this.aiSummarizer) {
        const outcome = await this.aiLimiter.run(() => this.aiSummarizer!.summarize(extraction));
        // BRW-R14a
        if (outcome?.status === 'success') {
          mode = 'ai';
          summaryText = outcome.result.summary;
          takeaways = outcome.result.takeaways;
        } else if (outcome?.status === 'failed') {
          // BRW-R14c
          warning = outcome.error;
        }
      }

      const summary: StoredPageSummary = {
        url: extraction.url,
        contentHash: extraction.contentHash,
        mode,
        summary: summaryText,
        takeaways,
        createdAt: new Date().toISOString(),
      };
      // BRW-R13b is enforced here by caching metadata and validated summary data, never original extracted page text.
      await this.storage.set({
        [cacheStorageKey]: {
          ...cache,
          [key]: summary,
        },
      });
      return { status: 'processed', summary, warning };
    } finally {
      this.inflight.delete(key);
    }
  }
}

export function createPageProcessingService(api: BrowserApi, aiSummarizer: AiSummarizer | null = null): PageProcessingService {
  return new PageProcessingService(api.storage.local, aiSummarizer);
}
