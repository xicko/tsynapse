export type ShortcutOptions = {
  readonly enabled?: boolean;
  readonly inTerminal?: string;
};

export function shortcutLabel(_letter: string): string | undefined {
  return undefined;
}

export function usePlainKey(_key: string, _run: () => void): void {}

export function useShortcut(_letter: string, _run: () => void, _options?: ShortcutOptions): void {}
