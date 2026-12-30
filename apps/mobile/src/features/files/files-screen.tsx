import { t } from '@lingui/core/macro';
import { Download, Folder, FolderSync, FolderTree, Inbox, Send } from '@tamagui/lucide-icons';
import { PageTabs, type PageTab } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { View } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { useTabInAddress } from '@/components/tab-in-address';
import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { useFolders } from '@/features/folders/folder-queries';
import { useTellPart } from '@/features/agents/overview/part-on-screen';
import { BrowseTab } from '@/features/explorer/browse-tab';
import { useHosts } from '@/features/explorer/hosts';
import { FoldersTab } from '@/features/folders/folders-tab';
import { isMissing } from '@/hub/is-missing';
import { useShownItem } from '@/navigation/details/shown-item';
import { SelectionBar } from '@/selection/selection-bar';

import { ArrivedTab } from './arrived/arrived-tab';
import { useNewArrivals } from './arrived/seen-arrivals';
import { FilesTab } from './files-tab';
import { useFiles } from './files-queries';
import type { FileOrder } from './keys';
import { downloadStore } from './on-device/downloads';
import { SentTab } from './sent/sent-tab';
import { fetchesHere } from './transfers/fetch-with-shell';
import { newsOf, underWay, type FilesTabName } from './transfers/transfer-news';
import { useTransfers } from './transfers/use-transfers';
import { useChosenEntries } from './use-chosen-entries';
import { openEntry } from './use-entry-menu';

function useFilesTabs(newArrivals: number, browses: boolean): readonly PageTab<FilesTabName>[] {
  const sending = underWay(useTransfers()).filter(({ record }) => record.kind === 'upload').length;
  const syncsFolders = !isMissing(useFolders().error);
  const arrived = downloadStore
    ? ({ name: 'arrived', label: t`Arrived`, icon: Inbox, count: newArrivals } as const)
    : ({ name: 'arrived', label: t`Downloads`, icon: Download } as const);
  const browse = { name: 'browse', label: t`Browse`, icon: FolderTree } as const;
  const folders = { name: 'folders', label: t`Synced folders`, icon: FolderSync } as const;
  return [
    { name: 'files', label: t`Files`, icon: Folder },
    ...(browses ? [browse] : []),
    ...(fetchesHere() ? [arrived] : []),
    { name: 'sent', label: t`Sent`, icon: Send, count: sending },
    ...(syncsFolders ? [folders] : []),
  ];
}

const orderIn = (text: string | undefined): FileOrder =>
  text === 'size' || text === 'oldest' ? text : 'newest';

export function FilesScreen() {
  const address = useLocalSearchParams();
  const [typed, setTyped] = useState(() => textIn(address, 'q') ?? '');
  const search = useSettled(typed.trim());
  const [order, setOrder] = useState(() => orderIn(textIn(address, 'order')));
  useKeepInAddress({ q: search || undefined, order: order === 'newest' ? undefined : order });
  useItemToOpen(openEntry);
  const { shown } = useShownItem();
  const files = useFiles(search, order);
  const chosen = useChosenEntries(files.data, shown);
  const transfers = useTransfers();
  const newArrivals = useNewArrivals(transfers);
  const { hosts, areAsked, hasSome } = useHosts();
  const browses = hasSome || (areAsked && textIn(address, 'tab') === 'browse');
  const tabs = useFilesTabs(newArrivals, browses);
  const [tab, setTab] = useTabInAddress<FilesTabName>([
    'files',
    ...tabs.slice(1).map(({ name }) => name),
  ]);
  useTellPart(tab === 'files' ? '/storage' : `/storage/${tab}`, '/storage');
  const { selection, actions } = chosen;

  return (
    <View flex={1} bg="$background">
      <PageTabs
        label={t`Kinds of files`}
        tabs={tabs}
        selected={tab}
        onSelect={setTab}
        instead={
          selection.choosing && tab === 'files' ? (
            <SelectionBar selection={selection} actions={actions} />
          ) : undefined
        }
      >
        {tab === 'files' ? (
          <FilesTab
            files={files}
            chosen={chosen}
            typed={typed}
            search={search}
            order={order}
            news={newsOf(transfers, newArrivals)}
            onType={setTyped}
            onOrder={setOrder}
            onTab={setTab}
          />
        ) : tab === 'browse' ? (
          <BrowseTab hosts={hosts} areAsked={areAsked} />
        ) : tab === 'arrived' ? (
          <ArrivedTab />
        ) : tab === 'sent' ? (
          <SentTab />
        ) : (
          <FoldersTab />
        )}
      </PageTabs>
    </View>
  );
}
