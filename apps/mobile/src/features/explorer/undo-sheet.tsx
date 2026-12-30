import { t } from '@lingui/core/macro';
import { Copy, FileArchive, PackageOpen, Scissors, Undo2 } from '@tamagui/lucide-icons';
import { BottomSheet, IconButton, pictures, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { FileRow } from '../files/file-row';

import { useJobs } from './explorer-queries';
import { undoable, whatItDid, whenAndWhat } from './job-words';
import type { Job, JobKind } from './provider';
import { useUndo } from './use-undo';

const sheetId = 'undo-sheet';

type OfOneDevice = { readonly deviceId: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'undo-sheet': SheetDefinition<{ payload: OfOneDevice }>;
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

function UndoableJobs({ deviceId }: OfOneDevice) {
  const { data, error, refetch, isLoading } = useJobs(deviceId);
  useTellMissing({ data, error, refetch, isLoading, holdsPage: false }, t`what can be undone`);
  const undo = useUndo(deviceId);
  const now = useNow();
  const [going, setGoing] = useState<string>();
  const jobs = undoable(data ?? []);

  const takeBack = async (job: Job) => {
    setGoing(job.id);
    const isTaken = await undo(job);
    setGoing(undefined);
    if (isTaken) await SheetManager.hide(sheetId);
  };

  if (jobs.length === 0) {
    return <Text color="$textMuted">{t`There is nothing left to undo.`}</Text>;
  }
  return (
    <YStack gap="$3" pb="$2">
      {jobs.map((job) => {
        const did = whatItDid(job);
        return (
          <FileRow key={job.id} name={did} icon={icons[job.kind]} detail={whenAndWhat(job, now)}>
            <IconButton
              label={t`Undo: ${did}`}
              icon={Undo2}
              busy={going === job.id}
              disabled={going !== undefined && going !== job.id}
              onPress={() => void takeBack(job)}
            />
          </FileRow>
        );
      })}
    </YStack>
  );
}

export function UndoSheet({ payload }: SheetProps<'undo-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`What can be undone`}>
      {payload ? <UndoableJobs {...payload} /> : null}
    </BottomSheet>
  );
}
