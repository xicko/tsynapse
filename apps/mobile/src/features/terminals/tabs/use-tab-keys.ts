import { useCloseView } from '@/desktop/use-close-view';
import { isCovered } from '@/keyboard/free-keys';
import { onApple } from '@/keyboard/on-apple';
import { hasPageKeys } from '@/keyboard/page-keys';
import { useShortcut, useTabKeys } from '@/keyboard/use-shortcut';

type TabKeys = {
  readonly enabled: boolean;
  readonly onStep: (step: 1 | -1) => void;
  readonly onClose: () => void;
};

export function useTerminalTabKeys({ enabled, onStep, onClose }: TabKeys): void {
  const work = enabled && hasPageKeys();
  const close = () => {
    if (!isCovered()) onClose();
  };
  useTabKeys(onStep, work);
  useShortcut('w', close, { enabled: work && !onApple(), inTerminal: 'w' });
  useCloseView(onClose, work);
}
