import { plural, t } from '@lingui/core/macro';
import { Folder } from '@tamagui/lucide-icons';
import { Card, confirm, Reveal, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { XStack } from 'tamagui';

import { percentOf } from '../file-facts';
import { FileRow } from '../file-row';
import type { TransferEngine } from './engine';
import { describeGroup, describeProblems, isSettled } from './group-text';
import { progressOf } from './grouped-transfers';
import { isSaved, isSent, type SentGroup, type Transfer } from './transfer';
import { PauseButton, RemedyButtons, RemoveButton } from './transfer-buttons';
import { Progress } from './transfer-row';
import { paceOf } from './transfer-text';
import { useTransferEngine } from './use-transfers';

type GroupRowProps = {
  readonly group: SentGroup;
  readonly transfers: readonly Transfer[];
  readonly bytesPerSecond: number | undefined;
  readonly now: number;
  readonly open: boolean;
  readonly foldable: boolean;
  readonly onToggle: () => void;
};

const isLeftAlone = (transfer: Transfer) => isSent(transfer) || isSaved(transfer);

function whatIsSent({ name, count }: SentGroup, done: number): string {
  if (done === 0) return t`Nothing of "${name}" is sent yet.`;
  return plural(count, {
    one: `${done} of # file of "${name}" is sent and stays.`,
    other: `${done} of # files of "${name}" are sent and stay.`,
  });
}

function whatIsThere({ name, count }: SentGroup, done: number): string {
  if (done === 0) return t`Nothing of "${name}" is downloaded yet.`;
  return plural(count, {
    one: `${done} of # file of "${name}" is downloaded and stays.`,
    other: `${done} of # files of "${name}" are downloaded and stay.`,
  });
}

function stopQuestion(group: SentGroup, transfers: readonly Transfer[]) {
  const isUpload = transfers[0]?.record.kind === 'upload';
  const { files: done } = progressOf(group, transfers);
  return {
    title: isUpload ? t`Stop this upload?` : t`Stop this download?`,
    message: isUpload ? whatIsSent(group, done) : whatIsThere(group, done),
    confirmLabel: isUpload ? t`Stop upload` : t`Stop download`,
    icon: 'stop',
    because: 'lost',
  } as const;
}

async function remove(
  engine: TransferEngine,
  group: SentGroup,
  transfers: readonly Transfer[],
): Promise<void> {
  const left = transfers.filter((transfer) => !isLeftAlone(transfer));
  if (left.length > 0 && !(await confirm(stopQuestion(group, transfers)))) return;
  await engine.cancel(...transfers.map(({ record }) => record.id));
}

export function GroupRow({
  group,
  transfers,
  bytesPerSecond,
  now,
  open,
  foldable,
  onToggle,
}: GroupRowProps) {
  const engine = useTransferEngine();
  const { name, sizeBytes } = group;
  const { doneBytes } = progressOf(group, transfers);
  const moving = transfers.some(({ phase }) => phase.name === 'moving');
  const problems = describeProblems(transfers);
  const buttons = { name, group, transfers };
  return (
    <Card p="$3" gap="$3">
      <FileRow name={name} icon={Folder} detail={describeGroup(group, transfers)}>
        <XStack>
          <PauseButton {...buttons} />
          <RemoveButton
            name={name}
            settled={transfers.every(isLeftAlone)}
            onPress={() => void remove(engine, group, transfers)}
          />
        </XStack>
      </FileRow>
      <Reveal open={!isSettled(transfers)} inGap="$3">
        <Progress
          name={name}
          percent={percentOf(doneBytes, sizeBytes)}
          moving={moving}
          pace={moving ? paceOf(sizeBytes - doneBytes, bytesPerSecond, now) : undefined}
        />
      </Reveal>
      <Reveal open={foldable} inGap="$3">
        <FoldHead dense open={open} onToggle={onToggle}>
          <Text fontSize="$3" color={problems ? '$dangerText' : '$color'}>
            {problems ?? t`The ${{ count: transfers.length }} files`}
          </Text>
        </FoldHead>
      </Reveal>
      <RemedyButtons {...buttons} />
    </Card>
  );
}
