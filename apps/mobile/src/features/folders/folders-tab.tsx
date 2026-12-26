import { FolderPlus } from '@tamagui/lucide-icons';
import { Card, EmptyState, FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { RefreshControl } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { ScrollView, Text, View } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useNodes } from '@/features/nodes/nodes-queries';
import { isMissing } from '@/hub/is-missing';
import { HeaderAction, NoHeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { FolderCard } from './folder-card';
import { useFolders, useFolderStates } from './folder-queries';
import { helpersOf } from './folder-text';
import { NotABackup } from './not-a-backup';
import { NotReady } from './not-ready';

const fewest = 2;

const newFolder = {
  label: 'New folder',
  icon: FolderPlus,
  onPress: () => void SheetManager.show('folder-sheet', { payload: {} }),
};

function Nothing({ canBegin }: { readonly canBegin: boolean }) {
  return (
    <Card>
      <Text role="heading" fontSize="$5" fontWeight="600">
        The same files on several computers
      </Text>
      <Text fontSize="$3" color="$textMuted">
        Choose a small folder and the computers that hold it. A change on one is on the others some
        seconds later, or as soon as they are on again.
      </Text>
      <Text fontSize="$3" color="$textMuted">
        {canBegin
          ? 'Begin with one folder, for example "Personal", and use it for a while before you add a second one.'
          : 'It needs two computers that you allow to do this. They are below.'}
      </Text>
    </Card>
  );
}

function useFoldersAndNodes() {
  const folders = useFolders();
  const nodes = useNodes();
  const refetch = () => Promise.all([folders.refetch(), nodes.refetch()]);
  const data = folders.data && nodes.data && { folders: folders.data, nodes: nodes.data };
  return { data, error: folders.error ?? nodes.error, refetch };
}

export function FoldersTab() {
  const query = useFoldersAndNodes();
  const wide = useHasSidebar();
  const states = useFolderStates((query.data?.folders.length ?? 0) > 0);
  const { refreshing, refresh } = useManualRefresh(query.refetch);

  if (query.data === undefined && isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which cannot sync folders."
      />
    );
  }
  return (
    <View flex={1} bg="$background">
      <QueryView query={query} loading="Loading the folders…" failed="Could not load the folders">
        {({ folders, nodes }) => {
          const helpers = helpersOf(nodes);
          const canBegin = helpers.filter(({ obstacle }) => !obstacle).length >= fewest;
          return (
            <>
              <ScrollView
                refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
              >
                <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
                  <NotABackup />
                  {folders.length === 0 ? <Nothing canBegin={canBegin} /> : null}
                  {folders.map((folder) => (
                    <FolderCard key={folder.id} folder={folder} nodes={nodes} states={states} />
                  ))}
                  <NotReady helpers={helpers} />
                </PageColumn>
              </ScrollView>
              {wide ? (
                canBegin ? (
                  <HeaderAction {...newFolder} />
                ) : (
                  <NoHeaderAction />
                )
              ) : canBegin ? (
                <FloatingButtons>
                  <FloatingButton {...newFolder} />
                </FloatingButtons>
              ) : null}
            </>
          );
        }}
      </QueryView>
    </View>
  );
}
