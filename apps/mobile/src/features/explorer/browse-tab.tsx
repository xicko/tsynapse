import { t } from '@lingui/core/macro';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { router, useLocalSearchParams } from 'expo-router';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useHasDetails } from '@/navigation/layout-store';
import { WaitingState } from '@/queries/waiting-state';

import { FolderPane } from './folder-pane';
import type { Hosts } from './hosts';
import { PlaceList } from './place-list';
import { addressOf, folderPage, keyOf, spotIn, spotOfKey, type Spot } from './spot';

const noPlace = {
  title: t`Choose a place`,
  message: t`Its folders and files appear here.`,
};

const show = (spot: Spot) => router.setParams(addressOf(spot));
const showNoPlace = () => router.setParams({ on: undefined, place: undefined, path: undefined });

type BrowseTabProps = { readonly hosts: Hosts; readonly areAsked: boolean };

export function BrowseTab({ hosts, areAsked }: BrowseTabProps) {
  const isWide = useHasDetails();
  const asked = spotIn(useLocalSearchParams());
  const spot = isWide ? asked : undefined;
  const open = (target: Spot) => (isWide ? show(target) : router.push(folderPage(target)));
  return (
    <ListAndDetails
      shown={spot && keyOf(spot)}
      nothing={noPlace}
      onLeave={showNoPlace}
      details={(key) => {
        const shown = spotOfKey(key);
        return shown ? <FolderPane spot={shown} onOpen={show} onUp={show} /> : null;
      }}
    >
      <ScrollView flex={1}>
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow}>
          {areAsked && hosts.open.length === 0 ? (
            <WaitingState
              message={t`Looking for its places…`}
              shape={<SkeletonGroup icon rows={3} heading />}
            />
          ) : (
            <PlaceList hosts={hosts} at={spot} onOpen={open} />
          )}
        </PageColumn>
      </ScrollView>
    </ListAndDetails>
  );
}
