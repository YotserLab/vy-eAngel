import { describe, expect, it, vi } from 'vitest';
import { publicAiError, requestAiSummary, validateAiSummaryPayload, type FetchLike } from './aiClient';
import type { AiProviderRuntimeConfig } from '../lib/aiConfig';

const config: AiProviderRuntimeConfig = {
  provider: 'openai',
  model: 'gpt-4o-mini',
  endpoint: 'https://api.openai.com/v1/chat/completions',
  keyStorage: 'local',
  enabled: true,
  privacyAcknowledged: true,
  apiKey: 'secret-key',
};

function aiResponse(content: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    async json() {
      return { choices: [{ message: { content: typeof content === 'string' ? content : JSON.stringify(content) } }] };
    },
  };
}

const validPayload = {
  summary: 'Resumo válido do artigo.',
  takeaways: ['ponto um', 'ponto dois', 'ponto três'],
};

describe('AI result validation', () => {
  it('BRW-R14a rejects oversized summaries wrong takeaway counts and oversized takeaways', () => {
    expect(validateAiSummaryPayload(validPayload)).not.toBeNull();
    expect(validateAiSummaryPayload({ ...validPayload, summary: 'x'.repeat(1001) })).toBeNull();
    expect(validateAiSummaryPayload({ ...validPayload, takeaways: ['apenas um'] })).toBeNull();
    expect(validateAiSummaryPayload({ ...validPayload, takeaways: ['a', 'b', 'c', 'd', 'e', 'f'] })).toBeNull();
    expect(validateAiSummaryPayload({ ...validPayload, takeaways: ['a', 'b', 'x'.repeat(161)] })).toBeNull();
  });
});

describe('AI request behavior', () => {
  it('BRW-R13a sends only article text capped at 12000 characters in the user message', async () => {
    const fetcher = vi.fn(async () => aiResponse(validPayload)) as unknown as FetchLike;
    await requestAiSummary(config, 'x'.repeat(15000), 'pt-BR', fetcher);

    const body = JSON.parse((fetcher as unknown as ReturnType<typeof vi.fn>).mock.calls[0][1].body);
    expect(body.messages[1].content).toHaveLength(12000);
    expect(JSON.stringify(body.messages[1])).not.toContain('cookie');
    expect((fetcher as unknown as ReturnType<typeof vi.fn>).mock.calls[0][1].headers.authorization).toBe('Bearer secret-key');
  });

  it('BRW-R14b retries once on 5xx and never retries on 4xx', async () => {
    let calls = 0;
    const failing5xx = (async () => {
      calls += 1;
      return calls === 1 ? aiResponse('', 500) : aiResponse(validPayload);
    }) as FetchLike;
    const result = await requestAiSummary(config, 'texto', 'pt-BR', failing5xx);
    expect(result.summary).toBe('Resumo válido do artigo.');
    expect(calls).toBe(2);

    let calls4xx = 0;
    const failing4xx = (async () => {
      calls4xx += 1;
      return aiResponse('', 401);
    }) as FetchLike;
    await expect(requestAiSummary(config, 'texto', 'pt-BR', failing4xx)).rejects.toThrow();
    expect(calls4xx).toBe(1);
  });

  it('BRW-R14c exposes only non-sensitive public error messages', () => {
    expect(publicAiError(new Error('network down'))).not.toContain('secret-key');
    expect(publicAiError({ kind: 'http-4xx' })).toContain('provedor');
  });
});
