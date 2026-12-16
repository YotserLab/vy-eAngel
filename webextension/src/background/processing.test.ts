import { describe, expect, it } from 'vitest';
import type { PageExtraction } from '../content/extract';
import { AutomaticAiConcurrencyLimiter, PageProcessingService } from './processing';

function storageMock() {
  const data: Record<string, unknown> = {};
  return {
    data,
    area: {
      async get(keys?: string | string[] | Record<string, unknown> | null) {
        if (typeof keys === 'string') {
          return { [keys]: data[keys] };
        }
        return { ...data };
      },
      async set(items: Record<string, unknown>) {
        Object.assign(data, items);
      },
      async remove(keys: string | string[]) {
        for (const key of Array.isArray(keys) ? keys : [keys]) {
          delete data[key];
        }
      },
    },
  };
}

function extraction(text = 'Acessibilidade é importante. Acessibilidade melhora leitura. O resumo deve priorizar acessibilidade.'): PageExtraction {
  return {
    url: 'https://example.com/article',
    title: 'Artigo',
    contentHash: text.length.toString(16),
    text,
    extractedAt: new Date().toISOString(),
    language: 'pt-BR',
  };
}

describe('page processing', () => {
  it('BRW-R06 BRW-R06b processes a URL plus content hash only once', async () => {
    const mock = storageMock();
    const service = new PageProcessingService(mock.area);
    const input = extraction();

    const first = await service.handleExtraction(input);
    const second = await service.handleExtraction(input);

    expect(first.status).toBe('processed');
    expect(second.status).toBe('duplicate');
    expect(second.summary?.summary).toBe(first.summary?.summary);
  });

  it('BRW-R06b processes changed content because the hash changes', async () => {
    const mock = storageMock();
    const service = new PageProcessingService(mock.area);

    const first = await service.handleExtraction(extraction('Primeiro conteúdo.'));
    const second = await service.handleExtraction(extraction('Segundo conteúdo maior.'));

    expect(first.status).toBe('processed');
    expect(second.status).toBe('processed');
  });

  it('BRW-R06b limits automatic AI work to one concurrent operation', async () => {
    const limiter = new AutomaticAiConcurrencyLimiter();
    let release!: () => void;
    const pending = new Promise<void>((resolve) => { release = resolve; });

    const first = limiter.run(async () => {
      await pending;
      return 'first';
    });
    const second = await limiter.run(async () => 'second');
    release();

    expect(second).toBeNull();
    expect(await first).toBe('first');
  });

  it('BRW-R06 caches validated summary metadata without original extracted text', async () => {
    const mock = storageMock();
    const service = new PageProcessingService(mock.area);
    const input = extraction('Texto original sensível da página. Acessibilidade é importante. Acessibilidade melhora leitura. Zebra circula no parque distante. Xilofone toca longe. Detalhe final irrelevante.');

    await service.handleExtraction(input);
    const serialized = JSON.stringify(mock.data);

    expect(serialized).not.toContain(input.text);
    expect(serialized).toContain('summary');
  });
});
