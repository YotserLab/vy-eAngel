import type { BrowserApi } from '../lib/browserApi';
import { loadAiRuntimeConfig } from '../lib/aiConfig';
import type { PageExtraction } from '../content/extract';
import { publicAiError, requestAiSummary, type AiSummaryResult, type FetchLike } from './aiClient';

export type AiPipelineOutcome =
  | { status: 'success'; result: AiSummaryResult }
  | { status: 'disabled' }
  | { status: 'failed'; error: string };

export interface AiSummarizer {
  summarize(extraction: PageExtraction): Promise<AiPipelineOutcome>;
}

// BRW-R13 and BRW-R14: AI summarization minimizes page content, validates responses and degrades safely to the local summary.
export class AiSummaryPipeline implements AiSummarizer {
  constructor(private readonly api: BrowserApi, private readonly fetcher: FetchLike) {}

  async summarize(extraction: PageExtraction): Promise<AiPipelineOutcome> {
    const config = await loadAiRuntimeConfig(this.api);
    // BRW-R06a
    if (!config || !config.enabled) {
      return { status: 'disabled' };
    }
    try {
      // BRW-R13a
      const result = await requestAiSummary(config, extraction.text, extraction.language, this.fetcher);
      return { status: 'success', result };
    } catch (error) {
      // BRW-R14c
      return { status: 'failed', error: publicAiError(error) };
    }
  }
}

export function createAiSummaryPipeline(api: BrowserApi, fetcher?: FetchLike): AiSummaryPipeline {
  const defaultFetcher = fetch.bind(globalThis) as unknown as FetchLike;
  return new AiSummaryPipeline(api, fetcher ?? defaultFetcher);
}
