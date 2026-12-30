import type { Place, ServerWish } from './provider';

export type ServerKind = NonNullable<Place['server']>;

export type ServerDraft = {
  readonly kind: ServerKind;
  readonly address: string;
  readonly login: string;
  readonly password: string;
  readonly port: number | undefined;
  readonly folder: string;
  readonly name: string;
  readonly isEncrypted: boolean;
};

export const newServer: ServerDraft = {
  kind: 'smb',
  address: '',
  login: '',
  password: '',
  port: undefined,
  folder: '',
  name: '',
  isEncrypted: true,
};

export function draftOf({ server = 'smb', name = '', address }: Place): ServerDraft {
  return {
    kind: server,
    address: address?.host ?? '',
    login: address?.login ?? '',
    password: '',
    port: address?.port,
    folder: address?.folder ?? '',
    name,
    isEncrypted: address?.isEncrypted ?? true,
  };
}

export const choosesEncryption = (kind: ServerKind): boolean => kind === 'ftp' || kind === 'webdav';

type Address = {
  readonly host: string;
  readonly login?: string;
  readonly port?: number;
  readonly folder?: string;
};

const written = /^(?:[a-z]+:)?\/\/|^/i;
const inParts =
  /^(?:(?<login>[^@/]*)@)?(?<host>\[[^\]]*\]|[^:/]*)(?::(?<port>\d+))?(?<folder>\/.*)?$/;

type Named = Pick<ServerDraft, 'kind'> & Partial<Pick<ServerDraft, 'isEncrypted'>>;

const named: Readonly<Record<string, Named>> = {
  smb: { kind: 'smb' },
  sftp: { kind: 'sftp' },
  ftp: { kind: 'ftp' },
  ftps: { kind: 'ftp', isEncrypted: true },
  http: { kind: 'webdav', isEncrypted: false },
  https: { kind: 'webdav', isEncrypted: true },
  dav: { kind: 'webdav', isEncrypted: false },
  davs: { kind: 'webdav', isEncrypted: true },
};

export function namedIn(address: string): Named | undefined {
  const typed = address.trim().toLowerCase();
  if (typed.startsWith('\\\\')) return named['smb'];
  const [, word = ''] = /^([a-z]+):\/\//.exec(typed) ?? [];
  return named[word];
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

const encryptionOf = ({ kind, isEncrypted }: ServerDraft) =>
  choosesEncryption(kind) ? { isEncrypted } : {};

export function wishOf(draft: ServerDraft): ServerWish {
  const { kind, address, port, password } = draft;
  const [login, folder, name] = [draft.login.trim(), draft.folder.trim(), draft.name.trim()];
  return {
    server: kind,
    ...addressIn(address),
    ...(port === undefined ? {} : { port }),
    ...given({ login, password, folder, name }),
    ...encryptionOf(draft),
  };
}

export const changeOf = (draft: ServerDraft): ServerWish => ({
  login: '',
  folder: '',
  port: 0,
  name: '',
  ...wishOf(draft),
});
