import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { useDesktopStore } from './desktop-store';
import { findShell } from './shell';

const usual = 100;
const sizes = [50, 67, 75, 80, 90, usual, 110, 125, 150, 175, 200] as const;

export type SizeStep = 'bigger' | 'smaller' | 'usual size';

function after(size: number, step: SizeStep): number {
  if (step === 'bigger') return sizes.find((other) => other > size) ?? size;
  if (step === 'smaller') return sizes.findLast((other) => other < size) ?? size;
  return usual;
}

export function changeSize(step: SizeStep): void {
  const size = useDesktopStore.getState().state?.sizePercent ?? usual;
  const wanted = after(size, step);
  if (wanted === size) return;
  findShell()
    ?.setSize(wanted)
    .catch(() => {
      const message = t`Try it again, or open the app again.`;
      showToast({ title: t`The size could not be changed`, message, tone: 'error' });
    });
}
