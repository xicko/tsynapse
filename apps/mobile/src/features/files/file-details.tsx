import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';
import { Download, Folder } from '@tamagui/lucide-icons';
import { Button, QuietButton } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { XStack, YStack } from 'tamagui';

import { Fact } from '@/components/facts';
import { QueryView } from '@/queries/query-view';
import { useOpenedAsRead } from '@/reading/use-opened-as-read';
import { fullTime, timeAgo, timeUntil } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { useHasDetails } from '@/navigation/layout-store';

import { BrowserDownload, DeleteEntry, type DetailsActions } from './entry-actions';
import { fileIsGone, groupCount, madeBy } from './entry-text';
import { entryOfFile, groupEntryId } from './file-entries';
import { deliveryDetails, formatBytes } from './file-facts';
import { FileRow } from './file-row';
import { useDeviceName, useFile, useFileGroup } from './files-queries';
import { DownloadActions } from './transfers/download-actions';
import { fetchesHere } from './transfers/fetch-with-shell';
import { isRunning } from './transfers/transfer';
import { useDownloadOf, useTransferEngine } from './transfers/use-transfers';
import { openEntry } from './use-entry-menu';
import { FileView } from './view/file-view';
import { OpenElsewhere } from './view/open-elsewhere';
import { viewKindOf } from './view/view-kind';

type DownloadProps = {
  readonly file: HubFile;
  readonly inRow: boolean;
  readonly onStarted: () => void;
};

const opensInApp = (file: HubFile) => file.isPage === true || viewKindOf(file) === 'document';

function PhoneDownload({ file, inRow, onStarted }: DownloadProps) {
  const isBeside = useHasDetails();
  const engine = useTransferEngine();
  const transfer = useDownloadOf(file.id);
  if (transfer?.phase.name === 'finished') {
    return <DownloadActions transfer={transfer} opensHere={opensInApp(file)} />;
  }
  const running = transfer !== undefined && isRunning(transfer);
  const download = () => {
    engine.download([file]);
    onStarted();
  };
  return (
    <>
      <Button
        justify="flex-start"
        look={file.isPage || isBeside ? 'outline' : 'primary'}
        icon={Download}
        disabled={running}
        onPress={download}
      >
        {running ? t`Downloading…` : t`Download`}
      </Button>
      <OpenElsewhere file={file} place={inRow ? 'row' : 'column'} />
    </>
  );
}

type FileDetailsProps = DetailsActions & { readonly inRow?: boolean };

type SentInProps = {
  readonly groupId: string;
  readonly folder: string | undefined;
  readonly inRow: boolean;
};

function SentIn({ groupId, folder, inRow }: SentInProps) {
  const { data } = useFileGroup(groupId);
  if (!data) return null;
  const place = [data.name, folder].filter(Boolean).join('/');
  if (!inRow)
    return (
      <Fact label={t`Sent in`} icon="folder">
        {place}
      </Fact>
    );
  return (
    <QuietActions more={t`More`}>
      <QuietButton
        icon={Folder}
        aria-label={t`Open ${{ name: data.name }}, ${{ count: groupCount(data) }}`}
        onPress={() => openEntry(groupEntryId(groupId))}
      >
        {place}
      </QuietButton>
    </QuietActions>
  );
}

type DetailsProps = FileDetailsProps & { readonly file: HubFile };

function Details({ file, inRow = false, onStarted, onDelete }: DetailsProps) {
  const Actions = inRow ? XStack : YStack;
  const now = useNow();
  const deviceName = useDeviceName(file.deviceId);
  const delivery = deliveryDetails(file, useDeviceName(file.recipientId), now);
  const { name, mediaType, sizeBytes, sha256, createdAt } = file;
  const { expiresAt, groupId, folder } = file;
  const entry = entryOfFile(file);
  useOpenedAsRead({ keys: groupId ? [] : [`file:${file.id}`], at: createdAt, from: file.deviceId });
  const expires = expiresAt && `${fullTime(expiresAt, now)} (${timeUntil(expiresAt, now)})`;
  return (
    <YStack gap="$4" pb="$2">
      <FileRow name={name} mediaType={mediaType} detail={formatBytes(sizeBytes)} whole />
      <FileView key={file.id} file={file} inRow={inRow} />
      <Actions gap={inRow ? '$2' : '$3'} flexWrap={inRow ? 'wrap' : 'nowrap'}>
        {fetchesHere() ? (
          <PhoneDownload file={file} inRow={inRow} onStarted={onStarted} />
        ) : (
          <BrowserDownload entry={entry} onStarted={onStarted} />
        )}
        <DeleteEntry entry={entry} inRow={inRow} onDelete={onDelete} />
      </Actions>
      {groupId ? <SentIn groupId={groupId} folder={folder} inRow={inRow} /> : null}
      <Fact label={t`Type`} icon="fileKind">
        {mediaType}
      </Fact>
      <Fact label={t`From`} icon="devices">
        {madeBy(file, deviceName)}
      </Fact>
      <Fact label={t`Delivery`} icon="delivery">
        {delivery}
      </Fact>
      <Fact
        label={t`Added`}
        icon="added"
      >{`${fullTime(createdAt, now)} (${timeAgo(createdAt, now)})`}</Fact>
      <Fact label={t`Expires`} icon="expires">
        {expires}
      </Fact>
      <Fact label="SHA-256" icon="hash" code>
        {sha256}
      </Fact>
    </YStack>
  );
}

type FileProps = FileDetailsProps & { readonly fileId: string };

export function FileDetails({ fileId, ...details }: FileProps) {
  return (
    <QueryView
      query={useFile(fileId)}
      loading={t`Loading the file…`}
      failed={t`Could not load this file`}
      gone={fileIsGone}
      fits="content"
    >
      {(file) => <Details file={file} {...details} />}
    </QueryView>
  );
}
