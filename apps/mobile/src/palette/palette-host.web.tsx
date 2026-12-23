import { useShortcut } from '@/keyboard/use-shortcut';

import { Palette } from './palette.web';
import { usePaletteStore } from './palette-store';

function toggle(): void {
  const { open, show, hide } = usePaletteStore.getState();
  if (open) hide();
  else show();
}

export function PaletteHost() {
  const open = usePaletteStore((state) => state.open);
  useShortcut('k', toggle, { inTerminal: 'p' });
  return open ? <Palette /> : null;
}
