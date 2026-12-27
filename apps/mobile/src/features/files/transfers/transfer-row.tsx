import { t } from '@lingui/core/macro';
import { Card, confirm, ProgressBar, Reveal, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { FileRow } from '../file-row';
import type { TransferEngine } from './engine';
import { isSaved, isSent, type Transfer } from './transfer';
import { PauseButton, RemedyButtons, RemoveButton } from './transfer-buttons';
import { describePace, describeTransfer, shownPercent } from './transfer-text';
import { useTransferEngine } from './use-transfers';

type TransferRowProps = {
  readonly transfer: Transfer;
  readonly now: number;
};

function removalQuestion({ record }: Transfer) {
  const isUpload = record.kind === 'upload';
  return {
    title: isUpload ? t`Stop this upload?` : t`Stop this download?`,
    message: t`What arrived of "${{ name: record.name }}" is thrown away.`,
    confirmLabel: isUpload ? t`Stop upload` : t`Stop download`,
    icon: 'stop',
    because: 'lost',
  } as const;
}

async function remove(engine: TransferEngine, transfer: Transfer) {
  const { record } = transfer;
  const asks = record.doneBytes > 0 && !isSent(transfer) && !isSaved(transfer);
  if (asks && !(await confirm(removalQuestion(transfer)))) return;
  await engine.cancel(record.id);
}

type ProgressProps = {
  readonly name: string;
  readonly percent: number;
  readonly moving: boolean;
  readonly pace: string | undefined;
};

export function Progress({ name, percent, moving, pace }: ProgressProps) {
  return (
    <YStack gap="$2">
      <ProgressBar
        label={t`Progress of ${name}`}
        percent={percent}
        tone={moving ? 'accent' : 'quiet'}
      />
      <Reveal open={pace !== undefined} inGap="$2">
        <Text fontSize="$2" color="$textMuted">
          {pace}
        </Text>
      </Reveal>
    </YStack>
  );
}

export function TransferRow({ transfer, now }: TransferRowProps) {
  const engine = useTransferEngine();
  const { record, phase } = transfer;
  const { name } = record;
  const buttons = { name, transfers: [transfer] };
  const showsProgress = phase.name !== 'finished' && phase.name !== 'stopped';
  return (
    <Card p="$3" gap="$3">
      <FileRow name={name} mediaType={record.mediaType} detail={describeTransfer(transfer, now)}>
        <XStack>
          <PauseButton {...buttons} />
          <RemoveButton
            name={name}
            settled={isSent(transfer) || isSaved(transfer)}
            onPress={() => void remove(engine, transfer)}
          />
        </XStack>
      </FileRow>
      <Reveal open={showsProgress} inGap="$3">
        <Progress
          name={name}
          percent={shownPercent(transfer)}
          moving={phase.name === 'moving'}
          pace={describePace(transfer, now)}
        />
      </Reveal>
      <RemedyButtons {...buttons} />
    </Card>
  );
}
