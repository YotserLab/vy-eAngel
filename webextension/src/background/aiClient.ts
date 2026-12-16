import type { BrowserApi } from '../lib/browserApi';
import { loadAiRuntimeConfig, type AiProviderRuntimeConfig } from '../lib/aiConfig';
import type { AiTestConnectionResult } from '../lib/protocol';

export interface AiSummaryResult {
  summary: string;
  takeaways: string[];
}

export interface FetchResponseLike {
  ok: boolean;
  status: number;
  json(): Promise<unknown>;
}

export type FetchLike = (input: string, init: {
  method: string;
  headers: Record<string, string>;
  body: string;
  signal: AbortSignal;
}) => Promise<FetchResponseLike>;

export class AiRequestError extends Error {
  constructor(
    message: string,
    readonly kind: 'network' | 'timeout' | 'http-4xx' | 'http-5xx' | 'invalid-response',
    readonly status?: number,
  ) {
    super(message);
  }
}

const requestTimeoutMs = 20000;
const maximumArticleCharacters = 12000;

function parseJsonContent(content: string): unknown {
  const stripped = content.trim().replace(/^```(?:json)?\s*/i, '').replace(/\s*```$/, '');
  return JSON.parse(stripped);
}

// BRW-R14a
export function validateAiSummaryPayload(value: unknown): AiSummaryResult | null {
  if (typeof value !== 'object' || value === null) {
    return null;
  }
  const record = value as Record<string, unknown>;
  const summary = record.summary;
  const takeaways = record.takeaways;
  if (typeof summary !== 'string' || !summary.trim() || summary.length > 1000) {
    return null;
  }
  if (!Array.isArray(takeaways) || takeaways.length < 3 || takeaways.length > 5) {
    return null;
  }
  if (!takeaways.every((item) => typeof item === 'string' && item.trim().length > 0 && item.length <= 160)) {
    return null;
  }
  return {
    summary: summary.trim(),
    takeaways: takeaways.map((item) => item.trim()),
  };
}

function responseContent(payload: unknown): string | null {
  const root = payload as Record<string, unknown> | null;
  const choices = root?.choices;
  if (!Array.isArray(choices) || choices.length === 0) {
    return null;
  }
  const first = choices[0] as Record<string, unknown>;
  const message = first.message as Record<string, unknown> | undefined;
  return typeof message?.content === 'string' ? message.content : null;
}

function chatBody(config: AiProviderRuntimeConfig, articleText: string, language: string): string {
  const outputLanguage = language && language !== 'und' ? language : 'o idioma detectado do artigo';
  return JSON.stringify({
    model: config.model,
    messages: [
      {
        role: 'system',
        content: `Resuma artigos web no idioma ${outputLanguage}. Responda somente JSON válido no formato {"summary":"até 1000 caracteres","takeaways":["3 a 5 itens de até 160 caracteres"]}.`,
      },
      {
        role: 'user',
        // BRW-R13a
        content: articleText.slice(0, maximumArticleCharacters),
      },
    ],
    temperature: 0.2,
    response_format: { type: 'json_object' },
  });
}

async function fetchWithTimeout(
  fetcher: FetchLike,
  config: AiProviderRuntimeConfig,
  articleText: string,
  language: string,
): Promise<FetchResponseLike> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), requestTimeoutMs);
  try {
    return await fetcher(config.endpoint, {
      method: 'POST',
      headers: {
        authorization: `Bearer ${config.apiKey}`,
        'content-type': 'application/json',
      },
      body: chatBody(config, articleText, language),
      signal: controller.signal,
    });
  } finally {
    clearTimeout(timeout);
  }
}

function classifyError(error: unknown): AiRequestError {
  if (error instanceof AiRequestError) {
    return error;
  }
  if (error instanceof DOMException && error.name === 'AbortError') {
    return new AiRequestError('tempo limite excedido', 'timeout');
  }
  return new AiRequestError('falha de rede', 'network');
}

async function requestOnce(
  fetcher: FetchLike,
  config: AiProviderRuntimeConfig,
  articleText: string,
  language: string,
): Promise<AiSummaryResult> {
  let response: FetchResponseLike;
  try {
    response = await fetchWithTimeout(fetcher, config, articleText, language);
  } catch (error) {
    throw classifyError(error);
  }

  // BRW-R14b
  if (response.status >= 400 && response.status < 500) {
    throw new AiRequestError(`provedor rejeitou a requisição com status ${response.status}`, 'http-4xx', response.status);
  }
  if (response.status >= 500) {
    throw new AiRequestError(`provedor falhou com status ${response.status}`, 'http-5xx', response.status);
  }

  const payload = await response.json();
  const content = responseContent(payload);
  if (!content) {
    throw new AiRequestError('resposta do provedor sem conteúdo', 'invalid-response');
  }
  try {
    const validated = validateAiSummaryPayload(parseJsonContent(content));
    if (!validated) {
      throw new AiRequestError('resposta do provedor fora do formato esperado', 'invalid-response');
    }
    return validated;
  } catch (error) {
    if (error instanceof AiRequestError) {
      throw error;
    }
    throw new AiRequestError('resposta do provedor não é JSON válido', 'invalid-response');
  }
}

// BRW-R14b
export async function requestAiSummary(
  config: AiProviderRuntimeConfig,
  articleText: string,
  language: string,
  fetcher: FetchLike,
): Promise<AiSummaryResult> {
  try {
    return await requestOnce(fetcher, config, articleText, language);
  } catch (error) {
    const classified = classifyError(error);
    if (classified.kind === 'http-4xx' || classified.kind === 'invalid-response') {
      throw classified;
    }
    return requestOnce(fetcher, config, articleText, language);
  }
}

export function publicAiError(error: unknown): string {
  const classified = classifyError(error);
  // BRW-R14c
  if (classified.kind === 'timeout') {
    return 'o provedor demorou mais de 20 segundos';
  }
  if (classified.kind === 'http-4xx') {
    return 'o provedor rejeitou a configuração ou a chave';
  }
  if (classified.kind === 'invalid-response') {
    return 'o provedor retornou uma resposta inválida';
  }
  return 'o provedor está indisponível no momento';
}

export async function testAiConnection(api: BrowserApi, fetcher: FetchLike): Promise<AiTestConnectionResult> {
  const config = await loadAiRuntimeConfig(api);
  if (!config) {
    return { ok: false, error: 'configuração ou chave ausente' };
  }
  try {
    // BRW-R11
    await requestAiSummary(config, 'Teste de conexão. Responda com um resumo curto e três takeaways.', 'pt-BR', fetcher);
    return { ok: true };
  } catch (error) {
    return { ok: false, error: publicAiError(error) };
  }
}
