import type { ServerWish } from './provider';

export type ServerKind = 'smb' | 'sftp';

export type ServerDraft = {
  readonly kind: ServerKind;
  readonly address: string;
  readonly login: string;
  readonly password: string;
  readonly port: number | undefined;
  readonly folder: string;
  readonly name: string;
};

export const newServer: ServerDraft = {
  kind: 'smb',
  address: '',
  login: '',
  password: '',
  port: undefined,
  folder: '',
  name: '',
};

type Address = {
  readonly host: string;
  readonly login?: string;
  readonly port?: number;
  readonly folder?: string;
};

const written = /^(?:[a-z]+:)?\/\/|^/i;
const inParts =
  /^(?:(?<login>[^@/]*)@)?(?<host>\[[^\]]*\]|[^:/]*)(?::(?<port>\d+))?(?<folder>\/.*)?$/;

export function kindIn(address: string): ServerKind | undefined {
  const typed = address.trim().toLowerCase();
  if (typed.startsWith('sftp://')) return 'sftp';
  return typed.startsWith('smb://') || typed.startsWith('\\\\') ? 'smb' : undefined;
}

export function addressIn(typed: string): Address {
  const address = typed.trim().replaceAll('\\', '/').replace(written, '');
  const { host = address, login, port, folder } = inParts.exec(address)?.groups ?? {};
  const [user] = login?.split(':') ?? [];
  const isBelow = folder !== undefined && folder !== '/';
  return {
    host,
    ...(user ? { login: user } : {}),
    ...(port ? { port: Number(port) } : {}),
    ...(isBelow ? { folder } : {}),
  };
}

const given = (part: Readonly<Record<string, string>>) =>
  Object.fromEntries(Object.entries(part).filter(([, text]) => text !== ''));

export function wishOf(draft: ServerDraft): ServerWish {
  const { kind, address, port, password } = draft;
  const [login, folder, name] = [draft.login.trim(), draft.folder.trim(), draft.name.trim()];
  return {
    server: kind,
    ...addressIn(address),
    ...(port === undefined ? {} : { port }),
    ...given({ login, password, folder, name }),
  };
}

export const changeOf = ({ login, password, name }: ServerDraft): ServerWish =>
  given({ login: login.trim(), password, name: name.trim() });
