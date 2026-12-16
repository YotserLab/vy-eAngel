export type AiProviderId = 'gemini' | 'groq' | 'openrouter' | 'deepseek' | 'openai' | 'mistral' | 'custom';

export interface AiProviderPreset {
  id: Exclude<AiProviderId, 'custom'>;
  label: string;
  endpoint: string;
  defaultModel: string;
  keyHelpUrl: string;
  keyHelpSteps: string[];
}

// BRW-R10
export const aiProviderPresets: Record<Exclude<AiProviderId, 'custom'>, AiProviderPreset> = {
  gemini: {
    id: 'gemini',
    label: 'Google Gemini',
    endpoint: 'https://generativelanguage.googleapis.com/v1beta/openai/chat/completions',
    defaultModel: 'gemini-2.0-flash',
    keyHelpUrl: 'https://aistudio.google.com/app/apikey',
    keyHelpSteps: ['Abra o Google AI Studio.', 'Entre com sua conta Google.', 'Crie uma chave de API e copie o valor.'],
  },
  groq: {
    id: 'groq',
    label: 'Groq',
    endpoint: 'https://api.groq.com/openai/v1/chat/completions',
    defaultModel: 'llama-3.3-70b-versatile',
    keyHelpUrl: 'https://console.groq.com/keys',
    keyHelpSteps: ['Abra o console da Groq.', 'Crie uma API key.', 'Copie a chave gerada.'],
  },
  openrouter: {
    id: 'openrouter',
    label: 'OpenRouter',
    endpoint: 'https://openrouter.ai/api/v1/chat/completions',
    defaultModel: 'openai/gpt-4o-mini',
    keyHelpUrl: 'https://openrouter.ai/keys',
    keyHelpSteps: ['Abra a página de chaves do OpenRouter.', 'Crie uma chave.', 'Copie a chave gerada.'],
  },
  deepseek: {
    id: 'deepseek',
    label: 'DeepSeek',
    endpoint: 'https://api.deepseek.com/chat/completions',
    defaultModel: 'deepseek-chat',
    keyHelpUrl: 'https://platform.deepseek.com/api_keys',
    keyHelpSteps: ['Abra a plataforma DeepSeek.', 'Crie uma API key.', 'Copie a chave gerada.'],
  },
  openai: {
    id: 'openai',
    label: 'OpenAI',
    endpoint: 'https://api.openai.com/v1/chat/completions',
    defaultModel: 'gpt-4o-mini',
    keyHelpUrl: 'https://platform.openai.com/api-keys',
    keyHelpSteps: ['Abra a plataforma OpenAI.', 'Crie uma secret key.', 'Copie a chave gerada.'],
  },
  mistral: {
    id: 'mistral',
    label: 'Mistral',
    endpoint: 'https://api.mistral.ai/v1/chat/completions',
    defaultModel: 'mistral-small-latest',
    keyHelpUrl: 'https://console.mistral.ai/api-keys/',
    keyHelpSteps: ['Abra o console Mistral.', 'Crie uma API key.', 'Copie a chave gerada.'],
  },
};

export const aiProviderIds = Object.keys(aiProviderPresets) as Array<Exclude<AiProviderId, 'custom'>>;

export function isAiProviderId(value: unknown): value is AiProviderId {
  return value === 'custom' || (typeof value === 'string' && aiProviderIds.includes(value as Exclude<AiProviderId, 'custom'>));
}

export function endpointForProvider(provider: AiProviderId, customEndpoint = ''): string {
  // BRW-R10
  return provider === 'custom' ? customEndpoint.trim() : aiProviderPresets[provider].endpoint;
}

export function defaultModelForProvider(provider: AiProviderId): string {
  return provider === 'custom' ? '' : aiProviderPresets[provider].defaultModel;
}
