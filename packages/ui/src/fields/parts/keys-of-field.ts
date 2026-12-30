import type { TextInputProps } from 'react-native';

type KeyEvent = Parameters<NonNullable<TextInputProps['onKeyPress']>>[0];

type KeyInBrowser = KeyEvent['nativeEvent'] & {
  readonly metaKey?: boolean;
  readonly ctrlKey?: boolean;
  readonly altKey?: boolean;
  readonly shiftKey?: boolean;
  readonly isComposing?: boolean;
  readonly keyCode?: number;
};

type KeysOfField = {
  readonly onSubmit?: (() => void) | undefined;
  readonly takesKey?: ((key: string) => boolean) | undefined;
};

const stillComposing = 229;

function nameOf(event: KeyInBrowser): string | undefined {
  const { key, metaKey, ctrlKey, altKey, shiftKey, isComposing, keyCode } = event;
  if (metaKey || ctrlKey || shiftKey || isComposing || keyCode === stillComposing) return undefined;
  return altKey ? `Alt+${key}` : key;
}

export function keysOfField({ onSubmit, takesKey }: KeysOfField) {
  return (event: KeyEvent) => {
    const pressed: KeyInBrowser = event.nativeEvent;
    const { key, metaKey, ctrlKey } = pressed;
    const name = nameOf(pressed);
    const isTaken = name !== undefined && takesKey?.(name) === true;
    const submits = key === 'Enter' && (metaKey === true || ctrlKey === true);
    if (isTaken || submits) event.preventDefault();
    if (submits) onSubmit?.();
  };
}
