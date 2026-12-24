import { Text } from 'tamagui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { AppTheme } from './app-theme';
import { useThemeStore } from './theme-store';

test('scrollbars and other parts of the browser follow the theme of the app', async () => {
  const remove = await drawInBrowser(
    <AppTheme>
      <Text>Devices</Text>
    </AppTheme>,
    390,
    844,
  );
  for (const theme of ['dark', 'light'] as const) {
    await doing(() => useThemeStore.getState().choose(theme));
    expect(document.documentElement.style.colorScheme).toBe(theme);
  }
  await remove();
});
