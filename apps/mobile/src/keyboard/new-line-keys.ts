import { ctrlJIsFree } from '@tsynapse/ui';

import { shortcutLabel } from './use-shortcut';

type Ways = { readonly ways: readonly (readonly string[])[] };

const onApple = () => shortcutLabel('k') === '⌘K';

const withoutShift = (): Ways => (onApple() ? { ways: [['↵']] } : { ways: [['Enter']] });
const withShift = (): Ways => (onApple() ? { ways: [['⇧', '↵']] } : { ways: [['Shift', 'Enter']] });

function withJ(): Ways {
  if (!ctrlJIsFree()) return { ways: [] };
  return onApple() ? { ways: [['⌃', 'J']] } : { ways: [['Ctrl', 'J']] };
}

export const newLineWhereEnterSends = (): Ways => ({
  ways: [...withShift().ways, ...withJ().ways],
});

export const newLineInText = (): Ways => ({ ways: [...withoutShift().ways, ...withJ().ways] });
