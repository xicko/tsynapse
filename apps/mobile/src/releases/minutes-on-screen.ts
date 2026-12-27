import { t } from '@lingui/core/macro';

type OnScreen = { readonly onScreenSeconds?: number; readonly neededSeconds?: number };

const oneMinute = 60;

export function minutesOnScreen({ onScreenSeconds = 0, neededSeconds = 0 }: OnScreen): string {
  const needed = Math.ceil(neededSeconds / oneMinute);
  const done = Math.min(Math.floor(onScreenSeconds / oneMinute), needed);
  return t`${done} of ${needed} minutes`;
}
