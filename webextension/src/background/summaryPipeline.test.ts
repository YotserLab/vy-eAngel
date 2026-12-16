import { describe, expect, it } from 'vitest';
import type { BrowserApi } from '../lib/browserApi';
import type { PageExtraction } from '../content/extract';
import { AiSummaryPipeline } from './summaryPipeline';
import { PageProcessingService } from './processing';
import type { FetchLike } from './aiClient';

function browserApiMock() {
  const localData: Record<string, unknown> = {};
  const syncData: Record<string, unknown> = {};
  const area = (data: Record<string, unknown>) => ({
    async get(keys?: string | string[] | Record<string, unknown> | null) {
      if (typeof keys === 'string') return { [keys]: data[keys] };
      return { ...data };
    },
    async set(items: Record<string, unknown>) { Object.assign(data, items); },
    async remove(keys: string | string[]) {
      for (const key of Array.isArray(keys) ? keys : [keys]) delete data[key];
    },
  });
  const api = {
    storage: { local: area(localData), sync: area(syncData) },
    runtime: { async sendMessage() { return undefined; }, onMessage: { addListener() {} } },
    tabs: { async query() { return []; }, async sendMessage() { return undefined; } },
  } as BrowserApi;
  return { api, localData, syncData };
}

function extraction(text = 'Texto do artigo longo o suficiente para resumir. '.repeat(30)): PageExtraction {
  return {
    url: 'https://example.com/artigo',
    title: 'Artigo',
    contentHash: 'abc123',
    text,
    extractedAt: new Date().toISOString(),
    language: 'pt-BR',
  };
}

const aiPayload = { summary: 'Resumo de IA validado.', takeaways: ['um', 'dois', 'três'] };

function fetcherReturning(payload: unknown, status = 200): FetchLike {
  return async () => ({
    ok: status >= 200 && status < 300,
    status,
    async json() { return { choices: [{ message: { content: JSON.stringify(payload) } }] }; },
  });
}

async function configureAi(api: BrowserApi): Promise<void> {
  await api.storage.local.set({
    aiProviderConfig: {
      provider: 'openai', model: 'gpt-4o-mini', endpoint: 'https://api.openai.com/v1/chat/completions',
      keyStorage: 'local', enabled: true, privacyAcknowledged: true,
    },
    aiProviderKey: 'test-key',
  });
}

describe('AI summary pipeline', () => {
  it('BRW-R06a is disabled when no provider is configured', async () => {
    const { api } = browserApiMock();
    const pipeline = new AiSummaryPipeline(api, fetcherReturning(aiPayload));
    expect((await pipeline.summarize(extraction())).status).toBe('disabled');
  });

  it('BRW-R14a returns validated AI summaries for configured providers', async () => {
    const { api } = browserApiMock();
    await configureAi(api);
    const pipeline = new AiSummaryPipeline(api, fetcherReturning(aiPayload));
    const outcome = await pipeline.summarize(extraction());
    expect(outcome.status).toBe('success');
    if (outcome.status === 'success') {
      expect(outcome.result.summary).toBe('Resumo de IA validado.');
      expect(outcome.result.takeaways).toHaveLength(3);
    }
  });

  it('BRW-R14c degrades to a non-sensitive failure outcome on provider errors', async () => {
    const { api } = browserApiMock();
    await configureAi(api);
    const pipeline = new AiSummaryPipeline(api, fetcherReturning({}, 401));
    const outcome = await pipeline.summarize(extraction());
    expect(outcome.status).toBe('failed');
    if (outcome.status === 'failed') {
      expect(outcome.error).not.toContain('test-key');
    }
  });
});

describe('processing with AI integration', () => {
  it('BRW-R13 BRW-R13b BRW-R14a stores validated AI summary and takeaways without original text', async () => {
    const { api, localData } = browserApiMock();
    await configureAi(api);
    const pipeline = new AiSummaryPipeline(api, fetcherReturning(aiPayload));
    const service = new PageProcessingService(api.storage.local, pipeline);

    const outcome = await service.handleExtraction(extraction());

    expect(outcome.summary?.mode).toBe('ai');
    expect(outcome.summary?.takeaways).toHaveLength(3);
    const cache = JSON.stringify(localData.pageSummaryCache);
    expect(cache).not.toContain('Texto do artigo longo');
  });

  it('BRW-R14 BRW-R14c falls back to the local summary with a warning when AI fails', async () => {
    const { api } = browserApiMock();
    await configureAi(api);
    const pipeline = new AiSummaryPipeline(api, fetcherReturning({}, 500));
    const service = new PageProcessingService(api.storage.local, pipeline);

    const outcome = await service.handleExtraction(extraction());

    expect(outcome.summary?.mode).toBe('local');
    expect(outcome.warning).toBeTruthy();
    expect(outcome.warning).not.toContain('test-key');
  });

  it('BRW-R14c uses the local summary without AI when no provider is configured', async () => {
    const { api } = browserApiMock();
    const pipeline = new AiSummaryPipeline(api, fetcherReturning(aiPayload));
    const service = new PageProcessingService(api.storage.local, pipeline);

    const outcome = await service.handleExtraction(extraction());

    expect(outcome.summary?.mode).toBe('local');
    expect(outcome.warning).toBeNull();
  });
});
