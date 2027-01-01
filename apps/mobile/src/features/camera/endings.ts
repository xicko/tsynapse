import { t } from '@lingui/core/macro';
import { ApiError } from '@tsynapse/api';

import { LostScreen } from '@/features/remote/screen/screen-connection';
import { failureMessage } from '@/hub/failure';
import { sentence } from '@/sentences/sentence';

const prefix = 'urn:tsynapse:camera:';

export type Told = { readonly title: string; readonly detail: string };

const endings: Readonly<Record<string, (name: string) => Told>> = {
  'in-use': () => ({
    title: t`Another program uses this camera`,
    detail: t`Close it there, or choose another camera.`,
  }),
  unplugged: () => ({ title: t`The camera is gone`, detail: t`It was unplugged.` }),
  'not-allowed': (name) => ({
    title: t`The computer does not allow it yet`,
    detail: t`Allow tsynapse to use the camera in the system settings of ${name}.`,
  }),
  'nobody-there': (name) => ({
    title: t`Nobody is logged in there`,
    detail: t`${name} cannot show who looks, so the camera stays off.`,
  }),
  'app-closed': (name) => ({
    title: t`tsynapse is not open there`,
    detail: t`Open the app on ${name}.`,
  }),
  'stopped-there': (name) => ({
    title: t`Stopped there`,
    detail: t`Somebody at ${name} ended it.`,
  }),
  'too-many': () => ({
    title: t`3 devices already look`,
    detail: t`Stop on one of them first.`,
  }),
  left: () => ({ title: t`The connection was lost`, detail: t`The camera is off again.` }),
  'time-over': () => ({ title: t`An hour has passed`, detail: t`The camera is off again.` }),
};

export const tellEnding = (word: string, name: string): Told =>
  endings[word]?.(name) ?? {
    title: t`The camera gives no picture`,
    detail: t`Check the camera on ${name}.`,
  };

export function tellFailure(error: unknown, name: string): Told {
  if (error instanceof LostScreen) return tellEnding(error.reason ?? 'left', name);
  const type = error instanceof ApiError ? error.problem?.type : undefined;
  if (type?.startsWith(prefix)) return tellEnding(type.slice(prefix.length), name);
  return { title: t`Could not show the camera`, detail: sentence(failureMessage(error)) };
}
