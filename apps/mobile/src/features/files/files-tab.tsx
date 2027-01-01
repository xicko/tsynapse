import { t } from '@lingui/core/macro';
import { FileSearch } from '@tamagui/lucide-icons';
import { QuietButton, Reveal, SearchField } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { XStack, YStack } from 'tamagui';

import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useShownItem } from '@/navigation/details/shown-item';
import { GroupedList } from '@/queries/grouped-list';
import { selectionMenu } from '@/selection/selection-bar';

import { EntryListRow } from './entry-list-row';
import { EntryPage } from './entry-page';
import { FileSpace } from './file-space';
import type { FileOrder } from './keys';
import { NewsLine } from './news-line';
import { OrderChoice } from './order-choice';
import { FileBeside } from './page/file-page';
import { openFileSearch } from './search/open-search';
import { shortestSearch } from './search/search-queries';
import type { FilesTabName, News } from './transfers/transfer-news';
import { UploadButton } from './upload-button';
import type { ChosenEntries } from './use-chosen-entries';
import type { useFiles } from './files-queries';

const nothingYet = {
  title: t`No files yet`,
  message: t`Upload a file, and every device on your tailnet can download it here.`,
};

const noFile = {
  title: t`Choose a file`,
  message: t`Where it comes from and what you can do with it appear here.`,
};

type FilesTabProps = {
  readonly files: ReturnType<typeof useFiles>;
  readonly chosen: ChosenEntries;
  readonly typed: string;
  readonly search: string;
  readonly order: FileOrder;
  readonly news: News | undefined;
  readonly onType: (text: string) => void;
  readonly onOrder: (order: FileOrder) => void;
  readonly onTab: (tab: FilesTabName) => void;
};

export function FilesTab({
  files,
  chosen: { selection, actions },
  typed,
  search,
  order,
  news,
  onType,
  onOrder,
  onTab,
}: FilesTabProps) {
  const { shown, isShown } = useShownItem();
  const nothingFound = {
    title: t`No file found`,
    message: t`Nothing here has "${search}" in its name.`,
    isPlain: true,
  };
  const isBare = files.data?.length === 0 && search === '' && typed === '';
  const header = (
    <YStack gap="$2" mt="$-1" pb="$2.5">
      {isBare ? null : (
        <XStack>
          <SearchField label={t`Search files`} value={typed} onChange={onType} />
        </XStack>
      )}
      <Reveal open={search.length >= shortestSearch} inGap="$2">
        <QuietActions more={t`More`}>
          <QuietButton
            icon={FileSearch}
            onPress={() => openFileSearch(search)}
          >{t`Search on all computers`}</QuietButton>
        </QuietActions>
      </Reveal>
      <FileSpace onPress={() => onOrder('size')} />
      <Reveal open={order !== 'newest'} inGap="$2">
        <OrderChoice order={order} onOrder={onOrder} />
      </Reveal>
      <Reveal open={news !== undefined} inGap="$2">
        {news ? <NewsLine news={news} onPress={() => onTab(news.tab)} /> : null}
      </Reveal>
    </YStack>
  );
  return (
    <ListAndDetails
      shown={shown}
      nothing={noFile}
      details={(id) => (
        <FileBeside entryId={id}>
          <EntryPage entryId={id} />
        </FileBeside>
      )}
    >
      <GroupedList
        query={files}
        header={header}
        headerStays
        loading={t`Loading files…`}
        shape={<SkeletonGroup icon={40} />}
        failed={t`Could not load files`}
        empty={search ? nothingFound : nothingYet}
        keyOf={({ id }) => id}
        renderItem={(entry) => (
          <EntryListRow
            entry={entry}
            shown={isShown(entry.id)}
            selection={selection}
            selectionActions={selectionMenu(selection, actions)}
          />
        )}
      />
      <UploadButton />
    </ListAndDetails>
  );
}
