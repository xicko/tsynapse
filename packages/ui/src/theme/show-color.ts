import { mutateThemes } from 'tamagui';

import type { ColorName } from './palette';
import { themesIn } from './themes';

export function showColor(color: ColorName) {
  const changed = Object.entries(themesIn(color)).map(([name, theme]) => ({ name, theme }));
  mutateThemes({ themes: changed, batch: 'color' });
}
