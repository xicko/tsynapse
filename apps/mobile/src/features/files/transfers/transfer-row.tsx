import { FolderOpen, Pause, Play, RotateCcw, X } from '@tamagui/lucide-icons';
import { Button, Card, confirm, showToast } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { FileRow } from '../file-row';
import { chooseFiles } from '../on-device/sources';
import { ProgressBar } from '../progress-bar';
import { DownloadActions } from './download-actions';
import { isRunning, isSent, type Remedy, type Transfer } from './transfer';
import type { TransferEngine } from './transfer-engine';
import { describeTransfer, shownPercent } from './transfer-text';
import { useTransferEngine } from './use-transfers';

type TransferRowProps = {
  readonly transfer: Transfer;
  readonly now: number;
};

function removalQuestion({ record, phase }: Transfer) {
  if (phase.name === 'finished') {
    return {
      title: 'Remove this download?',
      message: `This deletes the copy of "${record.name}" that the app keeps on this device.`,
      confirmLabel: 'Remove',
    };
  }
  const what = record.kind === 'upload' ? 'upload' : 'download';
  return {
    title: `Stop this ${what}?`,
    message: `What arrived of "${record.name}" is thrown away.`,
    confirmLabel: `Stop ${what}`,
  };
}

async function remove(engine: TransferEngine, transfer: Transfer) {
  const { record } = transfer;
  const asks = record.doneBytes > 0 && !isSent(transfer);
  if (asks && !(await confirm(removalQuestion(transfer)))) return;
  await engine.cancel(record.id);
}

async function chooseAgain(engine: TransferEngine, { record }: Transfer) {
  try {
    const [file] = await chooseFiles({ multiple: false });
    if (file) await engine.choose(record.id, file);
  } catch {
    showToast({ title: 'This file could not be opened', message: record.name, tone: 'error' });
  }
}

function remedyOf({ phase }: Transfer): Remedy {
  if (phase.name === 'needs-file') return 'choose';
  return phase.name === 'stopped' ? phase.remedy : 'none';
}

function RemedyButton({ transfer }: { readonly transfer: Transfer }) {
  const engine = useTransferEngine();
  const { id, name } = transfer.record;
  switch (remedyOf(transfer)) {
    case 'choose':
      return (
        <Button
          icon={FolderOpen}
          aria-label={`Choose ${name} again`}
          onPress={() => void chooseAgain(engine, transfer)}
        >
          Choose file
        </Button>
      );
    case 'restart':
      return (
        <Button
          icon={RotateCcw}
          aria-label={`Start ${name} again`}
          onPress={() => engine.resume(id)}
        >
          Start again
        </Button>
      );
    case 'continue':
      return (
        <Button icon={Play} aria-label={`Continue ${name}`} onPress={() => engine.resume(id)}>
          Continue
        </Button>
      );
    case 'none':
      return null;
  }
}

function PauseButton({ transfer }: { readonly transfer: Transfer }) {
  const engine = useTransferEngine();
  const { id, name } = transfer.record;
  if (isRunning(transfer)) {
    return (
      <Button
        look="ghost"
        width={44}
        p={0}
        icon={Pause}
        aria-label={`Pause ${name}`}
        onPress={() => engine.pause(id)}
      />
    );
  }
  if (transfer.phase.name !== 'paused') return null;
  return (
    <Button
      look="ghost"
      width={44}
      p={0}
      icon={Play}
      aria-label={`Continue ${name}`}
      onPress={() => engine.resume(id)}
    />
  );
}

export function TransferRow({ transfer, now }: TransferRowProps) {
  const engine = useTransferEngine();
  const { record, phase } = transfer;
  const showsProgress = phase.name !== 'finished' && phase.name !== 'stopped';
  return (
    <Card p="$3" gap="$3">
      <FileRow
        name={record.name}
        mediaType={record.mediaType}
        detail={describeTransfer(transfer, now)}
      >
        <XStack>
          <PauseButton transfer={transfer} />
          <Button
            look="ghost"
            width={44}
            p={0}
            icon={X}
            aria-label={`${isSent(transfer) ? 'Dismiss' : 'Remove'} ${record.name}`}
            onPress={() => void remove(engine, transfer)}
          />
        </XStack>
      </FileRow>
      {showsProgress ? (
        <ProgressBar
          label={`Progress of ${record.name}`}
          percent={shownPercent(transfer)}
          quiet={phase.name !== 'moving'}
        />
      ) : null}
      {phase.name === 'finished' && record.kind === 'download' ? (
        <DownloadActions transfer={transfer} />
      ) : null}
      <RemedyButton transfer={transfer} />
    </Card>
  );
}
