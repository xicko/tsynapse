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

function isPlain(event: KeyInBrowser): boolean {
  const { metaKey, ctrlKey, altKey, shiftKey, isComposing, keyCode } = event;
  return !(metaKey || ctrlKey || altKey || shiftKey || isComposing || keyCode === stillComposing);
}

export function keysOfField({ onSubmit, takesKey }: KeysOfField) {
  return (event: KeyEvent) => {
    const pressed: KeyInBrowser = event.nativeEvent;
    const { key, metaKey, ctrlKey } = pressed;
    const isTaken = isPlain(pressed) && takesKey?.(key) === true;
    const submits = key === 'Enter' && (metaKey === true || ctrlKey === true);
    if (isTaken || submits) event.preventDefault();
    if (submits) onSubmit?.();
  };
}
