import type { BrowserApi } from './browserApi';
import { defaultModelForProvider, endpointForProvider, isAiProviderId, type AiProviderId } from './providers';

export type AiKeyStorage = 'local' | 'sync';

export interface AiProviderConfigInput {
  provider: unknown;
  model: unknown;
  endpoint: unknown;
  keyStorage: unknown;
  enabled: unknown;
  privacyAcknowledged: unknown;
  apiKey: unknown;
}

export interface AiProviderConfig {
  provider: AiProviderId;
  model: string;
  endpoint: string;
  keyStorage: AiKeyStorage;
  enabled: boolean;
  privacyAcknowledged: boolean;
}

export interface AiProviderRuntimeConfig extends AiProviderConfig {
  apiKey: string;
}

export interface AiConfigValidation {
  valid: boolean;
  errors: Partial<Record<'provider' | 'model' | 'endpoint' | 'keyStorage' | 'apiKey' | 'privacyAcknowledged', string>>;
  config: AiProviderConfig | null;
}

const configStorageKey = 'aiProviderConfig';
const keyStorageKey = 'aiProviderKey';

function isHttpsUrl(value: string): boolean {
  try {
    return new URL(value).protocol === 'https:';
  } catch {
    return false;
  }
}

// BRW-R15b
export function validateAiConfigInput(input: AiProviderConfigInput): AiConfigValidation {
  const errors: AiConfigValidation['errors'] = {};
  const provider = isAiProviderId(input.provider) ? input.provider : null;
  if (!provider) {
    errors.provider = 'Escolha um provedor válido.';
  }

  const model = typeof input.model === 'string' ? input.model.trim() : '';
  if (!model) {
    errors.model = 'Informe o modelo.';
  }

  const endpoint = provider ? endpointForProvider(provider, typeof input.endpoint === 'string' ? input.endpoint : '') : '';
  if (!endpoint || !isHttpsUrl(endpoint)) {
    errors.endpoint = 'Informe um endpoint HTTPS válido.';
  }

  const keyStorage = input.keyStorage === 'local' || input.keyStorage === 'sync' ? input.keyStorage : null;
  // BRW-R12
  if (!keyStorage) {
    errors.keyStorage = 'Escolha explicitamente armazenamento local ou sincronizado.';
  }

  const apiKey = typeof input.apiKey === 'string' ? input.apiKey.trim() : '';
  if (!apiKey) {
    errors.apiKey = 'Informe a chave de API.';
  }

  const enabled = input.enabled === true;
  const privacyAcknowledged = input.privacyAcknowledged === true;
  // BRW-R11
  if (enabled && !privacyAcknowledged) {
    errors.privacyAcknowledged = 'Confirme que entendeu o envio do texto extraído ao provedor.';
  }

  const valid = Object.keys(errors).length === 0 && provider !== null && keyStorage !== null;
  return {
    valid,
    errors,
    config: valid ? {
      provider,
      model,
      endpoint,
      keyStorage,
      enabled,
      privacyAcknowledged,
    } : null,
  };
}

export async function saveAiProviderConfig(api: BrowserApi, input: AiProviderConfigInput): Promise<AiConfigValidation> {
  const validation = validateAiConfigInput(input);
  if (!validation.valid || !validation.config) {
    return validation;
  }

  const config = validation.config;
  // BRW-R12
  await api.storage.local.set({ [configStorageKey]: config });
  const selectedArea = config.keyStorage === 'sync' ? api.storage.sync : api.storage.local;
  const otherArea = config.keyStorage === 'sync' ? api.storage.local : api.storage.sync;
  await selectedArea.set({ [keyStorageKey]: input.apiKey });
  await otherArea.remove(keyStorageKey);
  return validation;
}

export async function loadAiProviderConfig(api: BrowserApi): Promise<{ config: AiProviderConfig | null; hasKey: boolean }> {
  const stored = await api.storage.local.get(configStorageKey);
  const config = stored[configStorageKey] as AiProviderConfig | undefined;
  if (!config || !isAiProviderId(config.provider)) {
    return { config: null, hasKey: false };
  }
  const area = config.keyStorage === 'sync' ? api.storage.sync : api.storage.local;
  const key = await area.get(keyStorageKey);
  return { config, hasKey: typeof key[keyStorageKey] === 'string' && key[keyStorageKey].length > 0 };
}

export async function loadAiRuntimeConfig(api: BrowserApi): Promise<AiProviderRuntimeConfig | null> {
  const { config, hasKey } = await loadAiProviderConfig(api);
  if (!config || !hasKey) {
    return null;
  }
  const area = config.keyStorage === 'sync' ? api.storage.sync : api.storage.local;
  const key = await area.get(keyStorageKey);
  const apiKey = key[keyStorageKey];
  // BRW-R12
  return typeof apiKey === 'string' && apiKey ? { ...config, apiKey } : null;
}

export function initialModelForProvider(provider: AiProviderId): string {
  return defaultModelForProvider(provider);
}
