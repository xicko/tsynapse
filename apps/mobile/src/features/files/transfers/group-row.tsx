import { ChevronDown, ChevronUp, Folder } from '@tamagui/lucide-icons';
import { Button, Card, confirm, Reveal } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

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

function stopQuestion(group: SentGroup, transfers: readonly Transfer[]) {
  const isUpload = transfers[0]?.record.kind === 'upload';
  const { files } = progressOf(group, transfers);
  const what = isUpload ? 'upload' : 'download';
  const done = isUpload ? 'sent' : 'downloaded';
  const start = files === 0 ? 'Nothing' : `${files} of ${group.count} files`;
  const stay = files === 0 ? `is ${done} yet` : `are ${done} and stay`;
  return {
    title: `Stop this ${what}?`,
    message: `${start} of "${group.name}" ${stay}.`,
    confirmLabel: `Stop ${what}`,
    destroys: true,
  };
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
        <Button
          look="ghost"
          justify="flex-start"
          px="$2"
          aria-expanded={open}
          iconAfter={open ? ChevronUp : ChevronDown}
          onPress={onToggle}
        >
          <Text color={problems ? '$dangerText' : '$color'}>
            {problems ?? `Show the ${transfers.length} files`}
          </Text>
        </Button>
      </Reveal>
      <RemedyButtons {...buttons} />
    </Card>
  );
}
