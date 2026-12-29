import { t } from '@lingui/core/macro';
import { ApiError } from '@tsynapse/api';

import { sentence } from '@/sentences/sentence';

import { reasonOfPhone } from './phone-reasons';
import type { Place } from './provider';

const kind = 'urn:tsynapse:explorer:';
const onThePhone = 'explorer.';

const statuses: Readonly<Record<string, number>> = {
  missing: 404,
  exists: 409,
  stale: 409,
  denied: 403,
  gone: 410,
  'bad-name': 422,
  unsupported: 422,
};

export function codeOf(error: unknown): string | undefined {
  const type = error instanceof ApiError ? error.problem?.type : undefined;
  return type?.startsWith(kind) ? type.slice(kind.length) : undefined;
}

export function toldLikeTheHub(error: unknown): unknown {
  const code = error instanceof Error && 'code' in error ? error.code : undefined;
  if (typeof code !== 'string' || !code.startsWith(onThePhone)) return error;
  const word = code.slice(onThePhone.length).replaceAll('_', '-');
  const detail = reasonOfPhone(word, error instanceof Error ? error.message : '');
  return new ApiError(statuses[word] ?? 502, { type: `${kind}${word}`, detail });
}

export function toldAtTheName(error: unknown): unknown {
  const code = codeOf(error);
  if (!(error instanceof ApiError) || !(code === 'exists' || code === 'bad-name')) return error;
  const message = code === 'exists' ? t`This name is taken here.` : sentence(error.message);
  return new ApiError(error.status, {
    ...error.problem,
    type: `${kind}${code}`,
    errors: [{ location: 'body.name', message }],
  });
}

export type Trouble = {
  readonly title: string;
  readonly message: string;
  readonly mayHelpAgain: boolean;
};

export const placeIsGone: Trouble = {
  title: t`This place is no longer connected`,
  message: t`Connect it again, then try again.`,
  mayHelpAgain: true,
};

export function troubleOf(error: unknown): Trouble | undefined {
  const code = codeOf(error);
  if (code === undefined || !(error instanceof ApiError)) return undefined;
  const told = sentence(error.message);
  switch (code) {
    case 'missing':
    case 'bad-name':
      return {
        title: t`This folder no longer exists`,
        message: t`It was renamed, moved or deleted.`,
        mayHelpAgain: false,
      };
    case 'gone':
      return placeIsGone;
    case 'denied':
      return {
        title: t`This folder cannot be opened`,
        message: told,
        mayHelpAgain: false,
      };
    case 'older-node':
      return {
        title: t`This computer needs an update`,
        message: told,
        mayHelpAgain: false,
      };
    default:
      return undefined;
  }
}

export const wordOfState: Readonly<Record<Exclude<Place['state'], 'ready'>, string>> = {
  asleep: t`Asleep`,
  login: t`Needs its password`,
  changed_key: t`Its key has changed`,
  unreachable: t`Does not answer`,
  needs_right: t`Needs your permission`,
};

export function troubleOfPlace({ state, reason }: Place): Trouble | undefined {
  if (state === 'ready') return undefined;
  return {
    title: wordOfState[state],
    message: reason ? sentence(reason) : '',
    mayHelpAgain: true,
  };
}

const endsTheFolder: readonly (string | undefined)[] = ['missing', 'gone', 'denied'];

export const mayStillShow = (error: unknown): boolean => !endsTheFolder.includes(codeOf(error));
