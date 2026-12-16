import type { BrowserApi } from '../lib/browserApi';
import { loadExternalTtsRuntimeConfig, type ExternalTtsRuntimeConfig } from '../lib/ttsConfig';
import type { TtsSpeakResult, TtsTestConnectionResult } from '../lib/protocol';

export interface TtsAudioResult {
  audioBase64: string;
  mimeType: string;
}

export interface TtsFetchResponseLike {
  status: number;
  arrayBuffer(): Promise<ArrayBuffer>;
}

export type TtsFetchLike = (input: string, init: {
  method: string;
  headers: Record<string, string>;
  body: string;
  signal: AbortSignal;
}) => Promise<TtsFetchResponseLike>;

export class TtsRequestError extends Error {
  constructor(
    message: string,
    readonly kind: 'network' | 'timeout' | 'http-4xx' | 'http-5xx' | 'invalid-response',
    readonly status?: number,
  ) {
    super(message);
  }
}

const requestTimeoutMs = 20000;
export const maximumNarrationCharacters = 5000;
const azureOutputFormat = 'audio-16khz-32kbitrate-mono-mp3';

function escapeSsml(text: string): string {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&apos;');
}

function buildRequest(config: ExternalTtsRuntimeConfig, text: string): { url: string; headers: Record<string, string>; body: string } {
  const capped = text.slice(0, maximumNarrationCharacters);
  // TTS-R02b
  if (config.providerKind === 'azure-speech') {
    return {
      url: `https://${config.region}.tts.speech.microsoft.com/cognitiveservices/v1`,
      headers: {
        'ocp-apim-subscription-key': config.apiKey,
        'content-type': 'application/ssml+xml',
        'x-microsoft-outputformat': azureOutputFormat,
        'user-agent': 'vy-eangel-browser-companion',
      },
      // TTS-R04a
      body: `<speak version="1.0" xml:lang="pt-BR"><voice name="${escapeSsml(config.voice)}">${escapeSsml(capped)}</voice></speak>`,
    };
  }
  // TTS-R02a
  const headers: Record<string, string> = { 'content-type': 'application/json' };
  if (config.apiKey) {
    headers.authorization = `Bearer ${config.apiKey}`;
  }
  return {
    url: config.endpoint,
    headers,
    // TTS-R04a
    body: JSON.stringify({
      model: config.model || 'tts-1',
      voice: config.voice,
      input: capped,
      response_format: 'mp3',
    }),
  };
}

function bytesToBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer);
  let binary = '';
  const chunk = 8192;
  for (let index = 0; index < bytes.length; index += chunk) {
    binary += String.fromCharCode(...bytes.subarray(index, index + chunk));
  }
  return btoa(binary);
}

function classifyError(error: unknown): TtsRequestError {
  if (error instanceof TtsRequestError) {
    return error;
  }
  if (error instanceof DOMException && error.name === 'AbortError') {
    return new TtsRequestError('tempo limite excedido', 'timeout');
  }
  return new TtsRequestError('falha de rede', 'network');
}

async function requestOnce(
  fetcher: TtsFetchLike,
  config: ExternalTtsRuntimeConfig,
  text: string,
): Promise<TtsAudioResult> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), requestTimeoutMs);
  let response: TtsFetchResponseLike;
  try {
    const request = buildRequest(config, text);
    response = await fetcher(request.url, {
      method: 'POST',
      headers: request.headers,
      body: request.body,
      signal: controller.signal,
    });
  } catch (error) {
    throw classifyError(error);
  } finally {
    clearTimeout(timeout);
  }

  // TTS-R04b
  if (response.status >= 400 && response.status < 500) {
    throw new TtsRequestError(`serviço de voz rejeitou a requisição com status ${response.status}`, 'http-4xx', response.status);
  }
  if (response.status >= 500) {
    throw new TtsRequestError(`serviço de voz falhou com status ${response.status}`, 'http-5xx', response.status);
  }

  const buffer = await response.arrayBuffer();
  if (!buffer || buffer.byteLength === 0) {
    throw new TtsRequestError('serviço de voz retornou áudio vazio', 'invalid-response');
  }
  return { audioBase64: bytesToBase64(buffer), mimeType: 'audio/mpeg' };
}

// TTS-R04 and TTS-R04b
export async function requestExternalTtsAudio(
  config: ExternalTtsRuntimeConfig,
  text: string,
  fetcher: TtsFetchLike,
): Promise<TtsAudioResult> {
  try {
    return await requestOnce(fetcher, config, text);
  } catch (error) {
    const classified = classifyError(error);
    if (classified.kind === 'http-4xx' || classified.kind === 'invalid-response') {
      throw classified;
    }
    return requestOnce(fetcher, config, text);
  }
}

export function publicTtsError(error: unknown): string {
  const classified = classifyError(error);
  // TTS-R04c
  if (classified.kind === 'timeout') {
    return 'o serviço de voz demorou mais de 20 segundos';
  }
  if (classified.kind === 'http-4xx') {
    return 'o serviço de voz rejeitou a configuração ou a chave';
  }
  if (classified.kind === 'invalid-response') {
    return 'o serviço de voz retornou uma resposta inválida';
  }
  return 'o serviço de voz está indisponível no momento';
}

export async function speakExternalTts(api: BrowserApi, text: string, fetcher: TtsFetchLike): Promise<TtsSpeakResult> {
  const config = await loadExternalTtsRuntimeConfig(api);
  // TTS-R01
  if (!config || !config.enabled) {
    return { ok: false, unavailable: true };
  }
  try {
    const audio = await requestExternalTtsAudio(config, text, fetcher);
    return { ok: true, audioBase64: audio.audioBase64, mimeType: audio.mimeType };
  } catch (error) {
    return { ok: false, error: publicTtsError(error) };
  }
}

export async function testExternalTtsConnection(api: BrowserApi, fetcher: TtsFetchLike): Promise<TtsTestConnectionResult> {
  const config = await loadExternalTtsRuntimeConfig(api);
  if (!config) {
    return { ok: false, error: 'configuração de voz ausente' };
  }
  try {
    // TTS-R06
    await requestExternalTtsAudio(config, 'Teste de voz do vy-eAngel.', fetcher);
    return { ok: true };
  } catch (error) {
    return { ok: false, error: publicTtsError(error) };
  }
}
