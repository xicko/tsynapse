import { plural, t } from '@lingui/core/macro';
import { Platform } from 'react-native';

import { inAList } from '@/sentences/in-a-list';

import { partOf } from '../entry-text';
import { progressOf } from './grouped-transfers';
import {
  hasProblem,
  isRunning,
  type Phase,
  type SentGroup,
  type Transfer,
  type UploadRecord,
} from './transfer';
import {
  bytesOf,
  describeConnecting,
  describeMovement,
  describeWaiting,
  recipientOf,
} from './transfer-text';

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

function describeUploads(first: UploadRecord, uploads: readonly UploadRecord[], count: number) {
  const name = recipientOf(first);
  const throughHub = uploads.filter(({ way }) => way !== 'direct').length;
  if (throughHub === 0) {
    return plural(count, {
      one: `# file arrived on ${name}. It went straight there.`,
      other: `# files arrived on ${name}. They went straight there.`,
    });
  }
  if (throughHub === uploads.length) {
    return plural(count, {
      one: `# file is on the hub. ${name} takes it from there.`,
      other: `# files are on the hub. ${name} takes them from there.`,
    });
  }
  return [
    plural(count, { one: '# file is sent.', other: '# files are sent.' }),
    plural(throughHub, {
      one: `${name} takes # of them from the hub.`,
      other: `${name} takes # of them from the hub.`,
    }),
  ].join(' ');
}

const topOf = (place: string) => place.split('/').slice(0, 3).join('/');

function placesOf(transfers: readonly Transfer[]): string {
  const places = transfers.flatMap(({ record }) =>
    record.kind === 'download' && record.savedIn ? [topOf(record.savedIn)] : [],
  );
  return inAList([...new Set(places)]);
}

function describeSettled(group: SentGroup, transfers: readonly Transfer[]): string {
  const { count } = group;
  const uploads = transfers.flatMap(({ record }) => (record.kind === 'upload' ? [record] : []));
  const [first] = uploads;
  if (first) return describeUploads(first, uploads, count);
  const done = transfers.length;
  const places = placesOf(transfers);
  if (done < count) {
    return places
      ? plural(count, {
          one: `${done} of # file saved in ${places}`,
          other: `${done} of # files saved in ${places}`,
        })
      : plural(count, {
          one: `${done} of # file downloaded to this device`,
          other: `${done} of # files downloaded to this device`,
        });
  }
  return places
    ? plural(count, { one: `# file saved in ${places}`, other: `# files saved in ${places}` })
    : plural(count, {
        one: '# file downloaded to this device',
        other: '# files downloaded to this device',
      });
}

function describeRunning(transfer: Transfer, files: string, bytes: string): string {
  const { record, phase } = transfer;
  switch (phase.name) {
    case 'moving':
      return [describeMovement(record), files, bytes].join(', ');
    case 'checking':
      return record.kind === 'upload'
        ? t`Reading the files, ${files}`
        : t`Checking the download, ${files}`;
    case 'connecting':
      return [describeConnecting(record), files].join(', ');
    case 'waiting':
      return describeWaiting(record, files);
    case 'waiting-for-wifi':
      return [t`Waits for Wi-Fi`, files].join(', ');
    case 'queued':
    case 'paused':
    case 'needs-file':
    case 'stopped':
    case 'finished':
      return [t`Waiting for its turn`, files].join(', ');
  }
}

const sentOf = (done: number, count: number) =>
  plural(count, { one: `${done} of # file sent.`, other: `${done} of # files sent.` });

export function describeGroup(group: SentGroup, transfers: readonly Transfer[]): string {
  if (isSettled(transfers)) return describeSettled(group, transfers);
  const { count, sizeBytes } = group;
  const { files: done, doneBytes } = progressOf(group, transfers);
  const files = partOf(done, count);
  const bytes = bytesOf({ doneBytes, sizeBytes });
  const running = transfers.filter(isRunning);
  for (const name of mostTelling) {
    const found = ofPhase(running, name);
    if (found) return describeRunning(found, files, bytes);
  }
  if (ofPhase(transfers, 'paused')) return `${[t`Paused`, files, bytes].join(', ')}.`;
  if (Platform.OS === 'web' && ofPhase(transfers, 'needs-file')) {
    const help = t`A browser cannot reopen files by itself. Choose them again to continue.`;
    return [sentOf(done, count), help].join(' ');
  }
  return transfers[0]?.record.kind === 'upload'
    ? sentOf(done, count)
    : plural(count, {
        one: `${done} of # file downloaded.`,
        other: `${done} of # files downloaded.`,
      });
}

export const needsHelp = (count: number) =>
  plural(count, { one: '# file needs your help', other: '# files need your help' });

export function describeProblems(transfers: readonly Transfer[]): string | undefined {
  const count = transfers.filter(hasProblem).length;
  if (count === 0) return undefined;
  return needsHelp(count);
}
