import type { TextInputProps } from 'react-native';

import { beginLine, ctrlJIsFree } from '../../components/new-line';

type KeyEvent = Parameters<NonNullable<TextInputProps['onKeyPress']>>[0];

type KeyInBrowser = KeyEvent['nativeEvent'] & {
  readonly code?: string;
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
const latin = /^[a-z]$/i;

const isOnJ = ({ key, code }: KeyInBrowser) =>
  latin.test(key) ? key.toLowerCase() === 'j' : code === 'KeyJ';

function nameOf({ key, metaKey, ctrlKey, altKey, shiftKey }: KeyInBrowser): string | undefined {
  if (metaKey || ctrlKey || shiftKey) return undefined;
  return altKey ? `Alt+${key}` : key;
}

function beginsLine(pressed: KeyInBrowser): boolean {
  const { metaKey, ctrlKey, altKey, shiftKey } = pressed;
  if (!ctrlKey || metaKey || altKey || shiftKey) return false;
  return isOnJ(pressed) && ctrlJIsFree();
}

export function keysOfField({ onSubmit, takesKey }: KeysOfField) {
  return (event: KeyEvent) => {
    const pressed: KeyInBrowser = event.nativeEvent;
    const { key, metaKey, ctrlKey, isComposing, keyCode } = pressed;
    if (isComposing || keyCode === stillComposing) return;
    const name = nameOf(pressed);
    const isTaken = name !== undefined && takesKey?.(name) === true;
    const submits = key === 'Enter' && (metaKey === true || ctrlKey === true);
    const begins = beginsLine(pressed);
    if (isTaken || submits || begins) event.preventDefault();
    if (submits) onSubmit?.();
    if (begins) beginLine();
  };
}
