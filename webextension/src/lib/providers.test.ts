import { describe, expect, it } from 'vitest';
import { aiProviderPresets, endpointForProvider } from './providers';

describe('AI provider presets', () => {
  it('BRW-R10 supports Gemini Groq OpenRouter DeepSeek OpenAI Mistral and custom endpoints', () => {
    expect(Object.keys(aiProviderPresets)).toEqual(['gemini', 'groq', 'openrouter', 'deepseek', 'openai', 'mistral']);
    expect(endpointForProvider('openai')).toBe('https://api.openai.com/v1/chat/completions');
    expect(endpointForProvider('custom', 'https://llm.example.com/v1/chat/completions')).toBe('https://llm.example.com/v1/chat/completions');
  });

  it('BRW-R11 provides provider-specific key creation guidance', () => {
    for (const preset of Object.values(aiProviderPresets)) {
      expect(preset.keyHelpUrl).toMatch(/^https:\/\//);
      expect(preset.keyHelpSteps.length).toBeGreaterThanOrEqual(3);
    }
  });
});
