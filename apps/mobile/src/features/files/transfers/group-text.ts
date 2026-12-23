import { Platform } from 'react-native';

import { countOf } from '../entry-text';
import { formatBytes } from '../file-facts';
import { progressOf } from './grouped-transfers';
import {
  hasProblem,
  isRunning,
  type Phase,
  type SentGroup,
  type Transfer,
  type UploadRecord,
} from './transfer';
import { awaitedBy, describeMovement, recipientOf } from './transfer-text';

const mostTelling: readonly Phase['name'][] = [
  'moving',
  'checking',
  'connecting',
  'waiting',
  'waiting-for-wifi',
  'queued',
];

const ofPhase = (transfers: readonly Transfer[], wanted: Phase['name']) =>
  transfers.find(({ phase }) => phase.name === wanted);

export const isSettled = (transfers: readonly Transfer[]) =>
  transfers.every(({ phase }) => phase.name === 'finished');

function describeUploads(uploads: readonly UploadRecord[], count: string): string {
  const [first] = uploads;
  if (!first) return count;
  const name = recipientOf(first);
  const throughHub = uploads.filter(({ way }) => way !== 'direct').length;
  if (throughHub === 0) return `${count} arrived on ${name}. They went straight there.`;
  if (throughHub === uploads.length) {
    return `${count} are on the hub. ${name} takes them from there.`;
  }
  return `${count} are sent. ${name} takes ${throughHub} of them from the hub.`;
}

const topOf = (place: string) => place.split('/').slice(0, 3).join('/');

function placesOf(transfers: readonly Transfer[]): string {
  const places = transfers.flatMap(({ record }) =>
    record.kind === 'download' && record.savedIn ? [topOf(record.savedIn)] : [],
  );
  return [...new Set(places)].join(', ');
}

function describeSettled(group: SentGroup, transfers: readonly Transfer[]): string {
  const count = countOf(group.count);
  const uploads = transfers.flatMap(({ record }) => (record.kind === 'upload' ? [record] : []));
  if (uploads.length > 0) return describeUploads(uploads, count);
  const missing = transfers.length < group.count;
  const files = missing ? `${transfers.length} of ${count}` : count;
  const places = placesOf(transfers);
  return places ? `${files} saved in ${places}` : `${files} downloaded to this device`;
}

function describeRunning(transfer: Transfer, files: string, bytes: string): string {
  const { record, phase } = transfer;
  switch (phase.name) {
    case 'moving':
      return `${describeMovement(record)}, ${files}, ${bytes}`;
    case 'checking':
      return record.kind === 'upload'
        ? `Reading the files, ${files}`
        : `Checking the download, ${files}`;
    case 'connecting':
      return `Connecting to ${recipientOf(record)}, ${files}`;
    case 'waiting':
      return `Waiting for ${awaitedBy(record)} at ${files}. It goes on by itself.`;
    case 'waiting-for-wifi':
      return `Waits for Wi-Fi, ${files}`;
    case 'queued':
    case 'paused':
    case 'needs-file':
    case 'stopped':
    case 'finished':
      return `Waiting for its turn, ${files}`;
  }
}

export function describeGroup(group: SentGroup, transfers: readonly Transfer[]): string {
  if (isSettled(transfers)) return describeSettled(group, transfers);
  const done = progressOf(group, transfers);
  const files = `${done.files} of ${countOf(group.count)}`;
  const bytes = `${formatBytes(done.doneBytes)} of ${formatBytes(group.sizeBytes)}`;
  const running = transfers.filter(isRunning);
  for (const name of mostTelling) {
    const found = ofPhase(running, name);
    if (found) return describeRunning(found, files, bytes);
  }
  if (ofPhase(transfers, 'paused')) return `Paused at ${files}, ${bytes}.`;
  if (Platform.OS === 'web' && ofPhase(transfers, 'needs-file')) {
    return `${files} sent. A browser cannot reopen files by itself. Choose them again to go on.`;
  }
  const kind = transfers[0]?.record.kind;
  return `${files} ${kind === 'upload' ? 'sent' : 'downloaded'}.`;
}

export function describeProblems(transfers: readonly Transfer[]): string | undefined {
  const count = transfers.filter(hasProblem).length;
  if (count === 0) return undefined;
  return count === 1 ? '1 file needs your help' : `${count} files need your help`;
}
