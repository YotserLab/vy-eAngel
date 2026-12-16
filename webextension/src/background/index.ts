import { getBrowserApi } from '../lib/browserApi';
import { pageExtractionMessageType, type PageExtraction } from '../content/extract';
import { createPageProcessingService } from './processing';
import { createAiSummaryPipeline } from './summaryPipeline';
import { aiTestConnectionMessageType, clearProcessingCacheMessageType, summaryEmptyMessageType, summaryReadyMessageType } from '../lib/protocol';
import { testAiConnection, type FetchLike } from './aiClient';

const api = getBrowserApi();

if (api) {
  const processing = createPageProcessingService(api, createAiSummaryPipeline(api));
  api.runtime.onMessage.addListener((message, _sender, sendResponse) => {
    const candidate = message as { type?: unknown; extraction?: PageExtraction };
    // BRW-R05
    if (candidate?.type === pageExtractionMessageType && candidate.extraction) {
      void processing.handleExtraction(candidate.extraction).then((outcome) => {
        if (outcome.summary) {
          sendResponse({ type: summaryReadyMessageType, summary: outcome.summary, warning: outcome.warning });
        } else {
          sendResponse({ type: summaryEmptyMessageType, reason: outcome.status === 'invalid' ? 'invalid' : 'unreadable' });
        }
      });
      return true;
    }
    // BRW-R15a
    if (candidate?.type === clearProcessingCacheMessageType) {
      void api.storage.local.remove('pageSummaryCache').then(() => sendResponse({ ok: true }));
      return true;
    }
    // BRW-R11
    if (candidate?.type === aiTestConnectionMessageType) {
      const fetcher = fetch.bind(globalThis) as unknown as FetchLike;
      void testAiConnection(api, fetcher).then(sendResponse);
      return true;
    }
    return undefined;
  });
}

export {};
