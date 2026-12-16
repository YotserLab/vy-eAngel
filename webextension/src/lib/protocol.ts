import type { PageExtraction } from '../content/extract';
import type { StoredPageSummary } from '../background/processing';

export interface PageExtractedMessage {
  type: 'vy-eangel.page-extracted';
  extraction: PageExtraction;
}

export interface SummaryReadyMessage {
  type: 'vy-eangel.summary-ready';
  summary: StoredPageSummary;
}

export interface SummaryEmptyMessage {
  type: 'vy-eangel.summary-empty';
  reason: 'invalid' | 'unreadable';
}

export const summaryReadyMessageType = 'vy-eangel.summary-ready';
export const summaryEmptyMessageType = 'vy-eangel.summary-empty';

export interface AiTestConnectionMessage {
  type: 'vy-eangel.ai-test-connection';
}

export interface AiTestConnectionResult {
  ok: boolean;
  error?: string;
}

export const aiTestConnectionMessageType = 'vy-eangel.ai-test-connection';

export const clearProcessingCacheMessageType = 'vy-eangel.clear-processing-cache';
export const popupReadPageMessageType = 'vy-eangel.popup-read-page';
export const popupTestAlertMessageType = 'vy-eangel.popup-test-alert';
export const popupNarrationMessageType = 'vy-eangel.popup-narration';

export interface PopupNarrationMessage {
  type: 'vy-eangel.popup-narration';
  action: 'listen' | 'pause' | 'stop';
}

export interface ClearProcessingCacheResult {
  ok: boolean;
}

export const ttsTestConnectionMessageType = 'vy-eangel.tts-test-connection';

export interface TtsTestConnectionResult {
  ok: boolean;
  error?: string;
}

export const ttsSpeakMessageType = 'vy-eangel.tts-speak';

export interface TtsSpeakMessage {
  type: 'vy-eangel.tts-speak';
  text: string;
}

export interface TtsSpeakResult {
  ok: boolean;
  audioBase64?: string;
  mimeType?: string;
  error?: string;
  unavailable?: boolean;
}
