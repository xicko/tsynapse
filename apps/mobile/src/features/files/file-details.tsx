import type { File as HubFile } from '@tsynapse/api';
import { Download, Trash2 } from '@tamagui/lucide-icons';
import { Button, ErrorState, LoadingState } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useProblem } from '@/queries/use-problem';
import { fullTime, timeAgo, timeUntil } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { deliveryDetails, formatBytes } from './file-facts';
import { FileRow } from './file-row';
import { useDeviceName, useFile } from './files-queries';
import { downloadStore } from './on-device/downloads';
import { DownloadActions } from './transfers/download-actions';
import { isGone } from './transfers/problems';
import { isRunning } from './transfers/transfer';
import { useDownloadOf, useTransferEngine } from './transfers/use-transfers';
import { useDownloadWithBrowser, useFileRemoval } from './use-file-menu';
import { FileView } from './view/file-view';

function Fact({ label, value }: { readonly label: string; readonly value: string | undefined }) {
  if (!value) return null;
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted">
        {label}
      </Text>
      <Text select="text" wordWrap="break-word">
        {value}
      </Text>
    </YStack>
  );
}

function Problem({ error }: { readonly error: unknown }) {
  if (!error) return null;
  return (
    <Text role="alert" fontSize="$3" color="$dangerText">
      {failureMessage(error)}
    </Text>
  );
}

type DownloadProps = { readonly file: HubFile; readonly onStarted: () => void };

function BrowserDownload({ file, onStarted }: DownloadProps) {
  const { download, isPending, error } = useDownloadWithBrowser(file);
  return (
    <>
      <Button
        justify="flex-start"
        look="primary"
        icon={Download}
        busy={isPending}
        onPress={() => download({ onSuccess: onStarted })}
      >
        Download
      </Button>
      <Problem error={error} />
    </>
  );
}

function PhoneDownload({ file, onStarted }: DownloadProps) {
  const engine = useTransferEngine();
  const transfer = useDownloadOf(file.id);
  if (transfer?.phase.name === 'finished') return <DownloadActions transfer={transfer} />;
  const running = transfer !== undefined && isRunning(transfer);
  const download = () => {
    engine.download(file);
    onStarted();
  };
  return (
    <Button
      justify="flex-start"
      look="primary"
      icon={Download}
      disabled={running}
      onPress={download}
    >
      {running ? 'Downloading…' : 'Download'}
    </Button>
  );
}

type DeleteButtonProps = { readonly file: HubFile; readonly onDelete: () => () => void };

function DeleteButton({ file, onDelete }: DeleteButtonProps) {
  const { askAndRemove, isPending, error } = useFileRemoval(file);
  return (
    <>
      <Button
        justify="flex-start"
        look="dangerSoft"
        icon={<Trash2 color="$dangerText" />}
        busy={isPending}
        onPress={() => void askAndRemove({ onSuccess: onDelete() })}
      >
        <Text color="$dangerText">{isPending ? 'Deleting…' : 'Delete'}</Text>
      </Button>
      <Problem error={error} />
    </>
  );
}

type FileDetailsProps = {
  readonly inRow?: boolean;
  readonly onStarted: () => void;
  readonly onDelete: () => () => void;
};

type DetailsProps = FileDetailsProps & { readonly file: HubFile };

function Details({ file, inRow = false, onStarted, onDelete }: DetailsProps) {
  const Actions = inRow ? XStack : YStack;
  const now = useNow();
  const deviceName = useDeviceName(file.deviceId);
  const delivery = deliveryDetails(file, useDeviceName(file.recipientId), now);
  const { name, mediaType, sizeBytes, sha256, createdAt } = file;
  const { expiresAt } = file;
  const expires = expiresAt && `${fullTime(expiresAt, now)} (${timeUntil(expiresAt, now)})`;
  return (
    <YStack gap="$4" pb="$2">
      <FileRow name={name} mediaType={mediaType} detail={formatBytes(sizeBytes)} whole />
      <FileView key={file.id} file={file} inRow={inRow} />
      <Actions gap={inRow ? '$2' : '$3'} flexWrap={inRow ? 'wrap' : 'nowrap'}>
        {downloadStore ? (
          <PhoneDownload file={file} onStarted={onStarted} />
        ) : (
          <BrowserDownload file={file} onStarted={onStarted} />
        )}
        <DeleteButton file={file} onDelete={onDelete} />
      </Actions>
      <Fact label="Type" value={mediaType} />
      <Fact label="From" value={deviceName} />
      <Fact label="Delivery" value={delivery} />
      <Fact label="Added" value={`${fullTime(createdAt, now)} (${timeAgo(createdAt, now)})`} />
      <Fact label="Expires" value={expires} />
      <Fact label="SHA-256" value={sha256} />
    </YStack>
  );
}

type FileProps = FileDetailsProps & { readonly fileId: string };

export function FileDetails({ fileId, ...details }: FileProps) {
  const { data, error, refetch } = useFile(fileId);
  const problem = useProblem(error);
  if (isGone(error)) {
    return <ErrorState title="This file is gone" message="It was deleted or it expired." />;
  }
  if (data) return <Details file={data} {...details} />;
  if (problem) {
    return (
      <ErrorState
        title="Could not load this file"
        message={problem}
        onRetry={() => void refetch()}
      />
    );
  }
  return <LoadingState message="Loading the file…" />;
}
