import { t } from '@lingui/core/macro';
import { FolderPlus } from '@tamagui/lucide-icons';
import { Card, FloatingButton, FloatingButtons, Text } from '@tsynapse/ui';
import { RefreshControl } from 'react-native';
import { ScrollView, View } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { AddComputerButton } from '@/features/nodes/first-computer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { NotReady } from '@/features/nodes/not-ready';
import { isMissing } from '@/hub/is-missing';
import { useNewKey } from '@/keyboard/use-new-key';
import { HeaderAction, NoHeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';
import { together } from '@/queries/together';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { openSheet } from '@/sheets/open-sheet';

import { FolderCard } from './folder-card';
import { useFolders, useFolderStates } from './folder-queries';
import { helpersOf, notOffered } from './folder-text';
import { FoldersShape } from './folders-shape';
import { NotABackup } from './not-a-backup';

const fewest = 2;

const newFolder = {
  label: t`New folder`,
  icon: FolderPlus,
  onPress: () => void openSheet('folder-sheet', {}),
};

type NothingProps = { readonly canBegin: boolean; readonly computers: number };

function Nothing({ canBegin, computers }: NothingProps) {
  return (
    <Card>
      <Text
        role="heading"
        fontSize="$5"
        fontWeight="600"
      >{t`The same files on several computers`}</Text>
      <Text
        fontSize="$3"
        color="$textMuted"
      >{t`Choose a small folder and the computers that hold it.`}</Text>
      {canBegin ? null : (
        <Text fontSize="$3" color="$textMuted">
          {computers < fewest
            ? t`It needs two computers with tsynapse.`
            : t`It needs two computers that you allow to do this. They are below.`}
        </Text>
      )}
      {computers < fewest ? <AddComputerButton /> : null}
    </Card>
  );
}

export function FoldersTab() {
  const query = together({ folders: useFolders(), nodes: useNodes() });
  const wide = useHasSidebar();
  const states = useFolderStates((query.data?.folders.length ?? 0) > 0);
  const helpers = helpersOf(query.data?.nodes ?? []);
  const canBegin = helpers.filter(({ obstacle }) => !obstacle).length >= fewest;
  useNewKey(newFolder.onPress, canBegin);
  const { refreshing, refresh } = useManualRefresh(query.refetch);

  if (query.data === undefined && isMissing(query.error)) {
    return <NeedsUpdate />;
  }
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={query}
        loading={t`Loading the folders…`}
        shape={<FoldersShape />}
        failed={t`Could not load the folders`}
      >
        {({ folders, nodes }) => {
          return (
            <>
              <ScrollView
                refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
              >
                <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
                  {canBegin || folders.length > 0 ? <NotABackup /> : null}
                  {folders.length === 0 ? (
                    <Nothing canBegin={canBegin} computers={helpers.length} />
                  ) : null}
                  {folders.map((folder) => (
                    <FolderCard key={folder.id} folder={folder} nodes={nodes} states={states} />
                  ))}
                  <NotReady
                    label={t`Computers that cannot hold one yet`}
                    capability="folders"
                    computers={helpers}
                    notOffered={notOffered}
                  />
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
