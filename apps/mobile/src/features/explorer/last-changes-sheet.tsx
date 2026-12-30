import { t } from '@lingui/core/macro';
import {
  Copy,
  FileArchive,
  PackageOpen,
  RotateCw,
  Scissors,
  TriangleAlert,
  Undo2,
} from '@tamagui/lucide-icons';
import { BottomSheet, IconButton, pictures, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { FileRow } from '../files/file-row';

import { useJobs } from './explorer-queries';
import {
  canBeTakenBack,
  hasFailed,
  kindUndoneBy,
  lastChanges,
  whatFailed,
  whatItDid,
  whenAndWhat,
} from './job-words';
import type { Job, JobKind } from './provider';
import { useRetry } from './use-retry';
import { useUndo } from './use-undo';

const sheetId = 'last-changes-sheet';

type OfOneDevice = { readonly deviceId: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'last-changes-sheet': SheetDefinition<{ payload: OfOneDevice }>;
  }
}

const icons = {
  copy: Copy,
  move: Scissors,
  trash: pictures.delete,
  delete: pictures.delete,
  restore: Undo2,
  zip: FileArchive,
  unzip: PackageOpen,
  measure: Copy,
} as const satisfies Record<JobKind, unknown>;

type ChangeProps = OfOneDevice & {
  readonly job: Job;
  readonly undoes: JobKind | undefined;
  readonly now: number;
  readonly going: string | undefined;
  readonly onGo: (going: string | undefined) => void;
};

function Change({ deviceId, job, undoes, now, going, onGo }: ChangeProps) {
  const undo = useUndo(deviceId);
  const retry = useRetry(deviceId);
  const failed = hasFailed(job) ? whatFailed(job, undoes, now) : undefined;
  const title = failed?.title ?? whatItDid(job);
  const go = async (way: 'undo' | 'retry', work: () => Promise<boolean | undefined>) => {
    onGo(`${way} ${job.id}`);
    const isGoing = await work();
    onGo(undefined);
    if (isGoing) await SheetManager.hide(sheetId);
  };
  const stateOf = (way: 'undo' | 'retry') => {
    const isGoing = going === `${way} ${job.id}`;
    return { busy: isGoing, disabled: going !== undefined && !isGoing };
  };
  return (
    <FileRow
      name={title}
      whole={failed !== undefined}
      icon={failed ? TriangleAlert : icons[job.kind]}
      detail={failed?.detail ?? whenAndWhat(job, now)}
    >
      {job.canRetry && retry ? (
        <IconButton
          label={t`Try again: ${title}`}
          icon={RotateCw}
          {...stateOf('retry')}
          onPress={() => void go('retry', () => retry(job, undoes))}
        />
      ) : null}
      {canBeTakenBack(job) ? (
        <IconButton
          label={t`Undo: ${title}`}
          icon={Undo2}
          {...stateOf('undo')}
          onPress={() => void go('undo', () => undo(job))}
        />
      ) : null}
    </FileRow>
  );
}

type ListProps = OfOneDevice & { readonly jobs: readonly Job[] };

function ListOfChanges({ deviceId, jobs }: ListProps) {
  const now = useNow();
  const [going, setGoing] = useState<string>();
  const changes = lastChanges(jobs);
  if (changes.length === 0) {
    return (
      <Text color="$textMuted">{t`What you copy, move or delete stands here for a day.`}</Text>
    );
  }
  return (
    <YStack gap="$3" pb="$2">
      {changes.map((job) => (
        <Change
          key={job.id}
          deviceId={deviceId}
          job={job}
          undoes={kindUndoneBy(job, jobs)}
          now={now}
          going={going}
          onGo={setGoing}
        />
      ))}
    </YStack>
  );
}

function LastChanges({ deviceId }: OfOneDevice) {
  return (
    <QueryView
      query={useJobs(deviceId)}
      loading={t`Reading the last changes…`}
      failed={t`Could not read the last changes`}
      fits="content"
    >
      {(jobs) => <ListOfChanges deviceId={deviceId} jobs={jobs} />}
    </QueryView>
  );
}

export function LastChangesSheet({ payload }: SheetProps<'last-changes-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Last changes`}>
      {payload ? <LastChanges {...payload} /> : null}
    </BottomSheet>
  );
}
