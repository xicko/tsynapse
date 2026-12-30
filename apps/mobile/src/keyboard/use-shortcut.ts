import type { SizeStep } from '@/desktop/size';

export type ShortcutOptions = {
  readonly enabled?: boolean;
  readonly inTerminal?: string;
  readonly whileTyping?: boolean;
};

export function shortcutLabel(_letter: string): string | undefined {
  return undefined;
}

export function useSizeKeys(_run: (step: SizeStep) => void, _enabled: boolean): void {}

export function useTabKeys(_go: (step: 1 | -1) => void, _enabled: boolean): void {}

export type ArrowKey = 'left' | 'right' | 'up' | 'down';

export function useArrowShortcut(_run: (arrow: ArrowKey) => void, _enabled: boolean): void {}

export function usePlainKey(_key: string, _run: () => void, _enabled: boolean): void {}

export function useKeyAfter(
  _first: string,
  _runs: Readonly<Record<string, () => void>>,
  _enabled: boolean,
): void {}

export function useHistoryKeys(_enabled: boolean): void {}

export function useShortcut(_letter: string, _run: () => void, _options?: ShortcutOptions): void {}
