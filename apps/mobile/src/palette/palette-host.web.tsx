import { whenLoaded } from '@tsynapse/ui';

import { useShortcut } from '@/keyboard/use-shortcut';

import { usePaletteStore } from './palette-store';

const Palette = whenLoaded(
  async () => (await import('./palette.web')).Palette,
  () => null,
);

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
