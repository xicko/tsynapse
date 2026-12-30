import { t } from '@lingui/core/macro';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { router, useLocalSearchParams } from 'expo-router';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useHasDetails } from '@/navigation/layout-store';
import { WaitingState } from '@/queries/waiting-state';

import { FolderSides, showFolders } from './folder-sides';
import type { Hosts } from './hosts';
import { PlaceList, usualPlaces } from './place-list';
import { folderPage, keyOf, type Spot } from './spot';
import { foldersIn, goneTo } from './two-folders';

const noPlace = {
  title: t`Choose a place`,
  message: t`Its folders and files appear here.`,
};

const showNoPlace = () => showFolders({ first: undefined, second: undefined, active: 'first' });

type BrowseTabProps = { readonly hosts: Hosts; readonly areAsked: boolean };

export function BrowseTab({ hosts, areAsked }: BrowseTabProps) {
  const isWide = useHasDetails();
  const folders = foldersIn(useLocalSearchParams());
  const spot = isWide ? folders[folders.active] : undefined;
  const open = (target: Spot) =>
    isWide ? showFolders(goneTo(folders, target)) : router.push(folderPage(target));
  return (
    <ListAndDetails
      shown={spot && keyOf(spot)}
      nothing={noPlace}
      onLeave={showNoPlace}
      stays
      sides={folders.first && folders.second ? 2 : 1}
      details={() => <FolderSides hosts={hosts} />}
    >
      <ScrollView flex={1}>
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow}>
          {areAsked && hosts.open.length === 0 ? (
            <WaitingState
              message={t`Looking for its places…`}
              shape={<SkeletonGroup icon rows={usualPlaces} heading />}
            />
          ) : (
            <PlaceList hosts={hosts} at={spot} onOpen={open} />
          )}
        </PageColumn>
      </ScrollView>
    </ListAndDetails>
  );
}
