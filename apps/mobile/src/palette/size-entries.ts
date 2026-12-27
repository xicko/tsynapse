import { Scaling, ZoomIn, ZoomOut } from '@tamagui/lucide-icons';

import { findShell } from '@/desktop/shell';
import { changeSize, type SizeStep } from '@/desktop/size';
import { shortcutLabel } from '@/keyboard/use-shortcut';

import type { Entry } from './entry';

const steps = [
  { step: 'bigger', label: 'Make everything bigger', key: '=', icon: ZoomIn },
  { step: 'smaller', label: 'Make everything smaller', key: '-', icon: ZoomOut },
  { step: 'usual size', label: 'Show everything in normal size', key: '0', icon: Scaling },
] as const satisfies readonly { readonly step: SizeStep; readonly [name: string]: unknown }[];

export function sizeEntries(): readonly Entry[] {
  if (!findShell()) return [];
  return steps.map(({ step, label, key, icon }) => ({
    id: step,
    kind: 'Action',
    label,
    words: 'text size zoom',
    keys: shortcutLabel(key),
    icon,
    staysHere: true,
    run: () => changeSize(step),
  }));
}
