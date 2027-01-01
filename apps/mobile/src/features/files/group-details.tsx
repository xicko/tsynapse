import { plural, t } from '@lingui/core/macro';
import type { FileGroup, File as HubFile } from '@tsynapse/api';
import { Download } from '@tamagui/lucide-icons';
import { Button, Problem, Row, Text } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import type { FlatListProps } from 'react-native';
import { XStack, YStack } from 'tamagui';

import { Fact } from '@/components/facts';
import { problemOf } from '@/hub/failure';
import { GroupedRowView, groupedRows, type GroupedRow } from '@/queries/grouped-list';
import { QueryView } from '@/queries/query-view';
import { useOpenedAsRead } from '@/reading/use-opened-as-read';
import { fullTime, timeAgo, timeUntil } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { useHasDetails } from '@/navigation/layout-store';

import { BrowserDownload, DeleteEntry, type DetailsActions } from './entry-actions';
import { groupCount, groupDelivery } from './entry-text';
import { groupEntryId, type StoredEntry } from './file-entries';
import { formatBytes } from './file-facts';
import { useDeviceName, useFileGroup, useGroupFiles } from './files-queries';
import { GroupBadge } from './group-badge';
import { filesByFolder } from './group-folders';
import { fetchesHere } from './transfers/fetch-with-shell';
import { isRunning } from './transfers/transfer';
import { usePhoneDownload } from './transfers/use-phone-download';
import { useTransfers } from './transfers/use-transfers';
import { openFile } from './use-entry-menu';
import { FileThumbnail } from './view/file-thumbnail';

type ContentsList = Pick<
  FlatListProps<GroupedRow<HubFile>>,
  'data' | 'keyExtractor' | 'renderItem'
> & { readonly ListHeaderComponent: ReactElement };

type GroupDetailsProps = DetailsActions & {
  readonly groupId: string;
  readonly inRow?: boolean;
  readonly draw: (list: ContentsList) => ReactElement;
};

type PhoneDownloadProps = Pick<DetailsActions, 'onStarted'> & { readonly entry: StoredEntry };

function PhoneDownload({ entry, onStarted }: PhoneDownloadProps) {
  const isBeside = useHasDetails();
  const { mutate, isPending, error } = usePhoneDownload();
  const running = useTransfers().some(
    (transfer) =>
      transfer.record.kind === 'download' &&
      isRunning(transfer) &&
      groupEntryId(transfer.record.group?.key ?? '') === entry.id,
  );
  return (
    <>
      <Button
        justify="flex-start"
        look={isBeside ? 'outline' : 'primary'}
        icon={Download}
        busy={isPending}
        disabled={running}
        onPress={() => mutate([entry], { onSuccess: onStarted })}
      >
        {running ? t`Downloading…` : t`Download`}
      </Button>
      <Problem>{problemOf(error)}</Problem>
    </>
  );
}

type FactsProps = DetailsActions & {
  readonly group: FileGroup;
  readonly inRow: boolean;
  readonly contents: ReturnType<typeof useGroupFiles>;
};

function GroupFacts({ group, inRow, contents, onStarted, onDelete }: FactsProps) {
  const now = useNow();
  const from = useDeviceName(group.deviceId);
  const delivery = groupDelivery(group, useDeviceName(group.recipientId));
  const entry: StoredEntry = { id: groupEntryId(group.id), group };
  const { name, sizeBytes, createdAt, expiresAt, arrived, count } = group;
  const missing = count - arrived;
  useOpenedAsRead({ keys: [`group:${group.id}`], at: createdAt, from: group.deviceId });
  const expires = expiresAt && `${fullTime(expiresAt, now)} (${timeUntil(expiresAt, now)})`;
  const Actions = inRow ? XStack : YStack;
  return (
    <YStack gap="$4" pb="$4">
      <XStack items="center" gap="$3">
        <GroupBadge previews={group.previews} />
        <YStack flex={1} minW={0}>
          <Text role="heading" fontWeight="500" select="text" wordWrap="break-word">
            {name}
          </Text>
          <Text fontSize="$2" color="$textMuted">
            {`${groupCount(group)}, ${formatBytes(sizeBytes)}`}
          </Text>
        </YStack>
      </XStack>
      <Actions gap={inRow ? '$2' : '$3'} flexWrap={inRow ? 'wrap' : 'nowrap'}>
        {fetchesHere() ? (
          <PhoneDownload entry={entry} onStarted={onStarted} />
        ) : (
          <BrowserDownload entry={entry} onStarted={onStarted} />
        )}
        <DeleteEntry entry={entry} inRow={inRow} onDelete={onDelete} />
      </Actions>
      <Fact label={t`Missing`} icon="missing">
        {missing > 0
          ? plural(missing, {
              one: '# file did not arrive yet',
              other: '# files did not arrive yet',
            })
          : undefined}
      </Fact>
      <Fact label={t`From`} icon="devices">
        {from}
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
      {contents.data ? null : (
        <QueryView
          query={contents}
          loading={t`Loading the files…`}
          failed={t`Could not load the files in it`}
          fits="content"
        >
          {() => null}
        </QueryView>
      )}
    </YStack>
  );
}

function ContentRow({ file }: { readonly file: HubFile }) {
  const { name, sizeBytes } = file;
  return (
    <Row
      title={name}
      titleLines={1}
      detail={formatBytes(sizeBytes)}
      leading={<FileThumbnail file={file} />}
      onPress={() => openFile(file)}
    />
  );
}

export function GroupDetails({ groupId, inRow = false, draw, ...actions }: GroupDetailsProps) {
  const contents = useGroupFiles(groupId);
  return (
    <QueryView
      query={useFileGroup(groupId)}
      loading={t`Loading the files…`}
      failed={t`Could not load these files`}
      gone={{
        title: t`These files no longer exist`,
        message: t`They were deleted or they expired.`,
      }}
      fits={inRow ? 'page' : 'content'}
    >
      {(group) =>
        draw({
          data: groupedRows(filesByFolder(contents.data ?? []), ({ id }) => id),
          keyExtractor: ({ key }) => key,
          renderItem: ({ item }) => (
            <GroupedRowView row={item} renderItem={(file) => <ContentRow file={file} />} />
          ),
          ListHeaderComponent: (
            <GroupFacts group={group} inRow={inRow} contents={contents} {...actions} />
          ),
        })
      }
    </QueryView>
  );
}
