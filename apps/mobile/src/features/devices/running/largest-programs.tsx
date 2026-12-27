import { t } from '@lingui/core/macro';
import type { RunningProgram } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { DataTable, type Column } from '@tsynapse/ui/content/data-table';
import { YStack } from 'tamagui';

import { percentShown } from '@/features/agents/load/load-words';
import { formatBytes } from '@/features/files/file-facts';
import { problemOf } from '@/hub/failure';

import { useEndProgram, type Computer } from './end-program';
import { useRunningPrograms } from './use-running-programs';

const columns: readonly Column<RunningProgram>[] = [
  { key: 'name', title: t`Program`, value: ({ name }) => name, width: 104 },
  {
    key: 'processor',
    title: t`Processor`,
    value: ({ percent }) => percent,
    text: ({ percent }) => percentShown(percent),
    numeric: true,
    width: 96,
  },
  {
    key: 'memory',
    title: t`Memory`,
    value: ({ memoryBytes }) => memoryBytes,
    text: ({ memoryBytes }) => formatBytes(memoryBytes),
    numeric: true,
    width: 96,
  },
];

const busiestFirst = { key: 'processor', descending: true } as const;
const nothing: readonly RunningProgram[] = [];
const canBeEnded = ({ canEnd }: RunningProgram) => canEnd;

export function LargestPrograms({ device }: { readonly device: Computer }) {
  const { data, error, refetch } = useRunningPrograms(device.id);
  const { end, isEnding } = useEndProgram(device);
  const items = data?.items ?? nothing;
  return (
    <YStack gap="$2">
      <DataTable
        label={t`Largest programs`}
        columns={columns}
        rows={items}
        keyOf={({ name }) => name}
        empty={t`No program is running.`}
        sortedBy={busiestFirst}
        pageSize={10}
        busy={isEnding || (!data && !error)}
        problem={problemOf(error)}
        onRetry={() => void refetch()}
        onPress={(program) => void end(program)}
        canPress={canBeEnded}
      />
      {items.some(canBeEnded) ? (
        <Text fontSize="$2" color="$textMuted">{t`Press a program to end it.`}</Text>
      ) : null}
      {data?.ownOnly ? (
        <Text
          fontSize="$2"
          color="$textMuted"
        >{t`macOS tells only about the programs of this account.`}</Text>
      ) : null}
    </YStack>
  );
}
