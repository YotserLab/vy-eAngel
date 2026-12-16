import { describe, expect, it } from 'vitest';
import { summarizeLocal } from './localSummary';

describe('local extractive summary', () => {
  it('BRW-R07 is deterministic extractive and limited to five sentences', () => {
    const text = [
      'Acessibilidade é essencial para leitura digital.',
      'Acessibilidade ajuda pessoas com deficiência a consumir conteúdo.',
      'Um resumo deve preservar as ideias principais.',
      'Acessibilidade também melhora a experiência de todos.',
      'Detalhes laterais são menos importantes.',
      'Zebra circula no parque distante.',
      'Xilofone toca longe do assunto.',
    ].join(' ');

    const first = summarizeLocal(text);
    const second = summarizeLocal(text);

    expect(first).toEqual(second);
    expect(first.sentenceCount).toBeLessThanOrEqual(5);
    expect(first.text).toContain('Acessibilidade');
    expect(first.text).not.toContain('Xilofone');
  });

  it('BRW-R07 truncates the fallback summary at seven hundred characters', () => {
    const sentence = `${'palavra '.repeat(80)}final.`;
    const result = summarizeLocal(`${sentence} ${sentence}`);

    expect(result.text.length).toBeLessThanOrEqual(700);
  });
});
