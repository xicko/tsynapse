import { ApiError } from '@tsynapse/api';
import { colorsOf } from '@tsynapse/ui';

import { useThemeStore } from '@/theme/theme-store';

import { emulatorTheme } from './emulator/emulator-theme';
import { useTerminalStore } from './terminal-store';

type ShellWish = {
  readonly foreground?: string;
  readonly background?: string;
  readonly withoutTmux?: true;
};

function wishFromHere(): ShellWish {
  const { theme, color } = useThemeStore.getState();
  const { foreground, background } = emulatorTheme(theme, colorsOf(theme, color));
  return {
    ...(foreground && background ? { foreground, background } : {}),
    ...(useTerminalStore.getState().outlivesNode ? {} : { withoutTmux: true }),
  };
}

function isUnknownToHub(error: unknown, wish: ShellWish): boolean {
  if (!(error instanceof ApiError) || error.status !== 422) return false;
  const places = Object.keys(wish).map((field) => `body.${field}`);
  return error.problem?.errors?.some(({ location = '' }) => places.includes(location)) ?? false;
}

export async function askForShell<Result>(
  ask: (wish: ShellWish) => Promise<Result>,
): Promise<Result> {
  const wish = wishFromHere();
  try {
    return await ask(wish);
  } catch (error) {
    if (!isUnknownToHub(error, wish)) throw error;
    return ask({});
  }
}
