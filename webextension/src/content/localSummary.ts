export interface LocalSummaryResult {
  text: string;
  sentenceCount: number;
}

const maximumSentences = 5;
const maximumCharacters = 700;
const stopWords = new Set([
  'a', 'o', 'as', 'os', 'de', 'do', 'da', 'dos', 'das', 'e', 'ou', 'em', 'um', 'uma', 'para', 'com', 'que', 'the', 'and', 'or', 'of', 'to', 'in', 'is', 'are',
]);

function splitSentences(text: string): string[] {
  return text
    .replace(/\s+/g, ' ')
    .trim()
    .split(/(?<=[.!?])\s+/)
    .map((sentence) => sentence.trim())
    .filter(Boolean);
}

function words(text: string): string[] {
  return text.toLocaleLowerCase().match(/[\p{L}\p{N}]+/gu) ?? [];
}

function truncateAtWord(text: string): string {
  if (text.length <= maximumCharacters) {
    return text;
  }
  return text.slice(0, maximumCharacters).replace(/\s+\S*$/, '').trimEnd();
}

export function summarizeLocal(extractedText: string): LocalSummaryResult {
  const sentences = splitSentences(extractedText);
  const frequency = new Map<string, number>();
  for (const sentence of sentences) {
    for (const word of words(sentence)) {
      if (!stopWords.has(word)) {
        frequency.set(word, (frequency.get(word) ?? 0) + 1);
      }
    }
  }

  const ranked = sentences
    .map((sentence, index) => {
      const tokens = words(sentence).filter((word) => !stopWords.has(word));
      const score = tokens.reduce((sum, word) => sum + (frequency.get(word) ?? 0), 0) / Math.max(1, tokens.length);
      return { sentence, index, score };
    })
    .sort((left, right) => right.score - left.score || left.index - right.index)
    .slice(0, maximumSentences)
    .sort((left, right) => left.index - right.index);

  // BRW-R07
  const selected = ranked.map((entry) => entry.sentence).join(' ');
  return {
    text: truncateAtWord(selected),
    sentenceCount: ranked.length,
  };
}
