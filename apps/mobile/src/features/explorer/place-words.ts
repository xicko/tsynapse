import { t } from '@lingui/core/macro';
import {
  Download,
  FileText,
  HardDrive,
  Hash,
  House,
  Image,
  MemoryStick,
  Monitor,
  Music,
  Network,
  Smartphone,
  Trash2,
  Video,
} from '@tamagui/lucide-icons';

import { formatBytes, percentOf } from '../files/file-facts';

import type { Place } from './provider';
import { wordOfState } from './troubles';

type PlaceKind = Place['kind'];
type PlaceState = Place['state'];

const names: Readonly<Record<PlaceKind, string>> = {
  home: t`Home`,
  desktop: t`Desktop`,
  documents: t`Documents`,
  downloads: t`Downloads`,
  pictures: t`Pictures`,
  music: t`Music`,
  videos: t`Videos`,
  storage: t`Storage`,
  card: t`SD card`,
  disk: t`Disk`,
  system: t`System`,
  trash: t`Trash`,
  server: t`Server`,
};

export const placeIcons = {
  home: House,
  desktop: Monitor,
  documents: FileText,
  downloads: Download,
  pictures: Image,
  music: Music,
  videos: Video,
  storage: Smartphone,
  card: MemoryStick,
  disk: HardDrive,
  system: Hash,
  trash: Trash2,
  server: Network,
} as const satisfies Record<PlaceKind, typeof House>;

const protocols: Readonly<Record<NonNullable<Place['server']>, string>> = {
  smb: 'SMB',
  sftp: 'SFTP',
  ftp: 'FTP',
  webdav: t`WebDAV`,
};

export const nameOfPlace = ({ kind, name }: Place): string => name ?? names[kind];

export function factsOfPlace({ state, server, freeBytes, totalBytes }: Place): string | undefined {
  if (state !== 'ready') return wordOfState[state];
  if (freeBytes !== undefined && totalBytes !== undefined) {
    return t`${{ available: formatBytes(freeBytes) }} free of ${{ total: formatBytes(totalBytes) }}`;
  }
  return server && protocols[server];
}

const isWrong: Readonly<Record<PlaceState, boolean>> = {
  ready: false,
  asleep: false,
  needs_right: false,
  login: true,
  changed_key: true,
  unreachable: true,
};

export const hasFault = ({ state }: Place): boolean => isWrong[state];

export const usedOf = ({ freeBytes, totalBytes }: Place): number | undefined =>
  freeBytes === undefined || !totalBytes
    ? undefined
    : percentOf(totalBytes - freeBytes, totalBytes);
