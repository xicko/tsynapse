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
  'too-large': 413,
  damaged: 422,
  locked: 422,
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

export function inASentence(error: unknown): unknown {
  if (!(error instanceof ApiError) || codeOf(error) === undefined) return error;
  const type = error.problem?.type ?? kind;
  return new ApiError(error.status, { ...error.problem, type, detail: sentence(error.message) });
}

function toldAt(field: string, error: ApiError, message: string): ApiError {
  const errors = [{ location: `body.${field}`, message }];
  return new ApiError(error.status, {
    ...error.problem,
    type: error.problem?.type ?? kind,
    errors,
  });
}

export function toldAtTheName(error: unknown): unknown {
  const code = codeOf(error);
  if (!(error instanceof ApiError) || !(code === 'exists' || code === 'bad-name')) return error;
  const message = code === 'exists' ? t`This name is taken here.` : sentence(error.message);
  return toldAt('name', error, message);
}

export type ServerField = 'folder' | 'host' | 'password';

const fieldOfServer: Readonly<Record<string, ServerField>> = {
  'bad-name': 'host',
  login: 'password',
  missing: 'folder',
  unreachable: 'host',
};

export function toldAtTheServer(error: unknown): unknown {
  const field = fieldOfServer[codeOf(error) ?? ''];
  if (!(error instanceof ApiError) || !field) return error;
  return toldAt(field, error, sentence(error.message));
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
    case 'login':
    case 'changed-key':
    case 'unreachable':
      return { title: wordOfServer[code], message: told, mayHelpAgain: true };
    case 'locked':
      return {
        title: t`This archive needs a password`,
        message: t`Unpack it with another app that asks for the password.`,
        mayHelpAgain: false,
      };
    case 'damaged':
    case 'too-large':
      return { title: t`This archive cannot be opened`, message: told, mayHelpAgain: false };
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

const wordOfServer = {
  login: t`Needs its password`,
  'changed-key': t`Its key has changed`,
  unreachable: t`Does not answer`,
} as const;

export const wordOfState: Readonly<Record<Exclude<Place['state'], 'ready'>, string>> = {
  asleep: t`Asleep`,
  login: wordOfServer.login,
  changed_key: wordOfServer['changed-key'],
  unreachable: wordOfServer.unreachable,
  needs_right: t`Needs your permission`,
};

const whyOfState: Readonly<Partial<Record<Place['state'], string>>> = {
  needs_right: t`Android shows this app the files of the phone only when you allow it to manage all files.`,
};

const stateOfCode: Readonly<Record<string, Place['state']>> = {
  login: 'login',
  'changed-key': 'changed_key',
  unreachable: 'unreachable',
};

export function stateSeen(error: unknown, hasAnswer: boolean): Place['state'] | undefined {
  if (error) return stateOfCode[codeOf(error) ?? ''];
  return hasAnswer ? 'ready' : undefined;
}

export function troubleOfPlace({ state, reason }: Place): Trouble | undefined {
  if (state === 'ready') return undefined;
  return {
    title: wordOfState[state],
    message: reason ? sentence(reason) : (whyOfState[state] ?? ''),
    mayHelpAgain: true,
  };
}

const endsTheFolder: readonly (string | undefined)[] = [
  'missing',
  'gone',
  'denied',
  'login',
  'changed-key',
  'locked',
  'damaged',
  'too-large',
];

export const mayStillShow = (error: unknown): boolean => !endsTheFolder.includes(codeOf(error));
