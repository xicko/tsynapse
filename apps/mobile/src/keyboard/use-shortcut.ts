export type ShortcutOptions = {
  readonly enabled?: boolean;
  readonly inTerminal?: string;
};

export function shortcutLabel(_letter: string): string | undefined {
  return undefined;
}

export type ArrowKey = 'left' | 'right' | 'up' | 'down';

export function useArrowShortcut(_run: (arrow: ArrowKey) => void, _enabled: boolean): void {}

export function usePlainKey(_key: string, _run: () => void): void {}

export function useShortcut(_letter: string, _run: () => void, _options?: ShortcutOptions): void {}
