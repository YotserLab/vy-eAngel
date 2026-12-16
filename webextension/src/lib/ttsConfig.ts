import type { BrowserApi } from './browserApi';

export type ExternalTtsProviderKind = 'openai-speech' | 'azure-speech';
export type ExternalTtsKeyStorage = 'local' | 'sync';

export interface ExternalTtsConfigInput {
  providerKind: unknown;
  endpoint: unknown;
  region: unknown;
  model: unknown;
  voice: unknown;
  keyStorage: unknown;
  enabled: unknown;
  consented: unknown;
  apiKey: unknown;
}

export interface ExternalTtsConfig {
  providerKind: ExternalTtsProviderKind;
  endpoint: string;
  region: string;
  model: string;
  voice: string;
  keyStorage: ExternalTtsKeyStorage;
  enabled: boolean;
  consented: boolean;
}

export interface ExternalTtsRuntimeConfig extends ExternalTtsConfig {
  apiKey: string;
}

export interface ExternalTtsValidation {
  valid: boolean;
  errors: Partial<Record<'providerKind' | 'endpoint' | 'region' | 'voice' | 'keyStorage' | 'apiKey' | 'consented', string>>;
  config: ExternalTtsConfig | null;
}

const configStorageKey = 'externalTtsConfig';
const keyStorageKey = 'externalTtsKey';

function isHttpsUrl(value: string): boolean {
  try {
    return new URL(value).protocol === 'https:';
  } catch {
    return false;
  }
}

// TTS-R02 and TTS-R02c
export function validateExternalTtsInput(input: ExternalTtsConfigInput): ExternalTtsValidation {
  const errors: ExternalTtsValidation['errors'] = {};
  const providerKind = input.providerKind === 'openai-speech' || input.providerKind === 'azure-speech'
    ? input.providerKind
    : null;
  if (!providerKind) {
    errors.providerKind = 'Escolha o tipo de serviço de voz.';
  }

  const endpoint = typeof input.endpoint === 'string' ? input.endpoint.trim() : '';
  // TTS-R02a
  if (providerKind === 'openai-speech' && !isHttpsUrl(endpoint)) {
    errors.endpoint = 'Informe um endpoint HTTPS válido.';
  }

  const region = typeof input.region === 'string' ? input.region.trim() : '';
  // TTS-R02b
  if (providerKind === 'azure-speech' && !region) {
    errors.region = 'Informe a região da assinatura Azure.';
  }

  const voice = typeof input.voice === 'string' ? input.voice.trim() : '';
  if (!voice) {
    errors.voice = 'Informe o nome da voz, por exemplo pt-BR-FranciscaNeural.';
  }

  const keyStorage = input.keyStorage === 'local' || input.keyStorage === 'sync' ? input.keyStorage : null;
  // TTS-R03
  if (!keyStorage) {
    errors.keyStorage = 'Escolha explicitamente armazenamento local ou sincronizado.';
  }

  const apiKey = typeof input.apiKey === 'string' ? input.apiKey.trim() : '';
  // TTS-R02b: Azure requires a subscription key; OpenAI-compatible endpoints may be keyless.
  if (providerKind === 'azure-speech' && !apiKey) {
    errors.apiKey = 'Informe a chave de assinatura.';
  }

  const enabled = input.enabled === true;
  const consented = input.consented === true;
  // TTS-R03
  if (enabled && !consented) {
    errors.consented = 'Confirme que entendeu o envio do texto narrado ao serviço configurado.';
  }

  const valid = Object.keys(errors).length === 0 && providerKind !== null && keyStorage !== null;
  return {
    valid,
    errors,
    config: valid ? {
      providerKind,
      endpoint,
      region,
      model: typeof input.model === 'string' ? input.model.trim() : '',
      voice,
      keyStorage,
      enabled,
      consented,
    } : null,
  };
}

// TTS-R01
export async function saveExternalTtsConfig(api: BrowserApi, input: ExternalTtsConfigInput): Promise<ExternalTtsValidation> {
  const validation = validateExternalTtsInput(input);
  if (!validation.valid || !validation.config) {
    return validation;
  }
  const config = validation.config;
  await api.storage.local.set({ [configStorageKey]: config });
  if (typeof input.apiKey === 'string' && input.apiKey.trim()) {
    // TTS-R03
    const selectedArea = config.keyStorage === 'sync' ? api.storage.sync : api.storage.local;
    const otherArea = config.keyStorage === 'sync' ? api.storage.local : api.storage.sync;
    await selectedArea.set({ [keyStorageKey]: input.apiKey.trim() });
    await otherArea.remove(keyStorageKey);
  }
  return validation;
}

export async function loadExternalTtsConfig(api: BrowserApi): Promise<{ config: ExternalTtsConfig | null; hasKey: boolean }> {
  const stored = await api.storage.local.get(configStorageKey);
  const config = stored[configStorageKey] as ExternalTtsConfig | undefined;
  if (!config || (config.providerKind !== 'openai-speech' && config.providerKind !== 'azure-speech')) {
    return { config: null, hasKey: false };
  }
  const area = config.keyStorage === 'sync' ? api.storage.sync : api.storage.local;
  const key = await area.get(keyStorageKey);
  return { config, hasKey: typeof key[keyStorageKey] === 'string' && key[keyStorageKey].length > 0 };
}

export async function loadExternalTtsRuntimeConfig(api: BrowserApi): Promise<ExternalTtsRuntimeConfig | null> {
  const { config } = await loadExternalTtsConfig(api);
  if (!config) {
    return null;
  }
  const area = config.keyStorage === 'sync' ? api.storage.sync : api.storage.local;
  const key = await area.get(keyStorageKey);
  const apiKey = typeof key[keyStorageKey] === 'string' ? key[keyStorageKey] : '';
  // TTS-R03
  return { ...config, apiKey };
}

export async function clearExternalTtsConfig(api: BrowserApi): Promise<void> {
  // TTS-R01
  await api.storage.local.remove(configStorageKey);
  await api.storage.local.remove(keyStorageKey);
  await api.storage.sync.remove(keyStorageKey);
}
