import type { File as HubFile } from '@tsynapse/api';
import { Download, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, confirm, ErrorState, LoadingState, showToast } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';
import { Button, Spinner, Text, YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useProblem } from '@/queries/use-problem';

import { deliveryDetails, exactTime, formatBytes, timeAgo, timeUntil } from './file-facts';
import { FileRow } from './file-row';
import { useBrowserDownload, useDeleteFile, useDeviceName, useFile } from './files-queries';
import { downloadStore } from './on-device/downloads';
import { DownloadActions } from './transfers/download-actions';
import { isGone } from './transfers/problems';
import { isRunning } from './transfers/transfer';
import { useDownloadOf, useTransferEngine } from './transfers/use-transfers';
import { useNow } from './use-now';

const sheetId = 'file-sheet';
const shareOfScreen = 0.7;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'file-sheet': SheetDefinition<{ payload: { readonly fileId: string } }>;
  }
}

const close = () => void SheetManager.hide(sheetId);

function Fact({ label, value }: { readonly label: string; readonly value: string | undefined }) {
  if (!value) return null;
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$color9">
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
    <Text role="alert" fontSize="$3" color="$red9">
      {failureMessage(error)}
    </Text>
  );
}

function BrowserDownload({ file }: { readonly file: HubFile }) {
  const { mutate, isPending, error } = useBrowserDownload();
  const download = () =>
    mutate(file.id, {
      onSuccess: () => {
        close();
        showToast({ title: 'Your browser downloads the file', message: file.name });
      },
    });
  return (
    <>
      <Button
        justify="flex-start"
        themeInverse
        icon={Download}
        disabled={isPending}
        aria-disabled={isPending}
        aria-busy={isPending}
        onPress={download}
      >
        Download
      </Button>
      <Problem error={error} />
    </>
  );
}

function PhoneDownload({ file }: { readonly file: HubFile }) {
  const engine = useTransferEngine();
  const transfer = useDownloadOf(file.id);
  if (transfer?.phase.name === 'finished') return <DownloadActions transfer={transfer} />;
  const running = transfer !== undefined && isRunning(transfer);
  const download = () => {
    engine.download(file);
    close();
  };
  return (
    <Button
      justify="flex-start"
      themeInverse
      icon={Download}
      disabled={running}
      aria-disabled={running}
      onPress={download}
    >
      {running ? 'Downloading…' : 'Download'}
    </Button>
  );
}

function DeleteButton({ file }: { readonly file: HubFile }) {
  const { mutate, isPending, error } = useDeleteFile();
  const remove = async () => {
    const sure = await confirm({
      title: 'Delete this file?',
      message: `"${file.name}" is deleted from the hub for every device.`,
      confirmLabel: 'Delete',
    });
    if (!sure) return;
    mutate(file.id, {
      onSuccess: () => {
        close();
        showToast({ title: 'File deleted', message: file.name });
      },
    });
  };
  return (
    <>
      <Button
        justify="flex-start"
        theme="red"
        icon={isPending ? <Spinner size="small" color="$red10" /> : <Trash2 color="$red10" />}
        disabled={isPending}
        aria-disabled={isPending}
        aria-busy={isPending}
        onPress={() => void remove()}
      >
        <Text color="$red10">{isPending ? 'Deleting…' : 'Delete'}</Text>
      </Button>
      <Problem error={error} />
    </>
  );
}

function FileDetails({ file }: { readonly file: HubFile }) {
  const now = useNow();
  const deviceName = useDeviceName(file.deviceId);
  const delivery = deliveryDetails(file, useDeviceName(file.recipientId), now);
  const { name, mediaType, sizeBytes, sha256, createdAt } = file;
  const { expiresAt } = file;
  const expires = expiresAt && `${exactTime(expiresAt, now)} (${timeUntil(expiresAt, now)})`;
  return (
    <YStack gap="$4" pb="$2">
      <FileRow name={name} mediaType={mediaType} detail={formatBytes(sizeBytes)} whole />
      <YStack gap="$3">
        {downloadStore ? <PhoneDownload file={file} /> : <BrowserDownload file={file} />}
        <DeleteButton file={file} />
      </YStack>
      <Fact label="Type" value={mediaType} />
      <Fact label="From" value={deviceName} />
      <Fact label="Delivery" value={delivery} />
      <Fact label="Added" value={`${exactTime(createdAt, now)} (${timeAgo(createdAt, now)})`} />
      <Fact label="Expires" value={expires} />
      <Fact label="SHA-256" value={sha256} />
    </YStack>
  );
}

function FileContent({ fileId }: { readonly fileId: string }) {
  const { data, error, refetch } = useFile(fileId);
  const problem = useProblem(error);
  if (isGone(error)) {
    return <ErrorState title="This file is gone" message="It was deleted or it expired." />;
  }
  if (data) return <FileDetails file={data} />;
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

export function FileSheet({ payload }: SheetProps<'file-sheet'>) {
  const { height } = useWindowDimensions();
  return (
    <BottomSheet id={sheetId} title="File">
      <ScrollView style={{ maxHeight: height * shareOfScreen }}>
        {payload ? <FileContent fileId={payload.fileId} /> : null}
      </ScrollView>
    </BottomSheet>
  );
}
