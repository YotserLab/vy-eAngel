export interface StorageAreaApi {
  get(keys?: string | string[] | Record<string, unknown> | null): Promise<Record<string, unknown>>;
  set(items: Record<string, unknown>): Promise<void>;
  remove(keys: string | string[]): Promise<void>;
}

export interface BrowserApi {
  storage: {
    local: StorageAreaApi;
    sync: StorageAreaApi;
  };
  runtime: {
    openOptionsPage?(): void;
    sendMessage(message: unknown): Promise<unknown>;
    onMessage: {
      addListener(listener: (message: unknown, sender: unknown, sendResponse: (response?: unknown) => void) => unknown): void;
    };
  };
  tabs: {
    query(queryInfo: { active?: boolean; currentWindow?: boolean }): Promise<Array<{ id?: number; url?: string }>>;
    sendMessage(tabId: number, message: unknown): Promise<unknown>;
  };
}

declare global {
  var browser: BrowserApi | undefined;
  var chrome: BrowserApi | undefined;
}

export function getBrowserApi(): BrowserApi | null {
  return globalThis.browser ?? globalThis.chrome ?? null;
}
