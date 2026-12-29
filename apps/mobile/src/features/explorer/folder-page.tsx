import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useEffectEvent } from 'react';
import { View } from 'tamagui';

import { useHasDetails } from '@/navigation/layout-store';

import { FolderPane } from './folder-pane';
import { useHosts } from './hosts';
import { nameOfHost } from './place-list';
import { allPlaces, folderPage, spotIn, type Spot } from './spot';

function MoveBesidePlaces({ spot }: { readonly spot: Spot | undefined }) {
  const router = useRouter();
  const move = useEffectEvent(() => router.dismissTo(allPlaces(spot)));
  useEffect(() => move(), []);
  return null;
}

function Folder({ spot }: { readonly spot: Spot }) {
  const router = useRouter();
  const { hosts } = useHosts();
  const host = [...hosts.open, ...hosts.away].find(({ deviceId }) => deviceId === spot.deviceId);
  return (
    <View flex={1} bg="$background">
      {host ? <Stack.Screen options={{ title: nameOfHost(host) }} /> : null}
      <FolderPane
        spot={spot}
        onOpen={(deeper) => router.push(folderPage(deeper))}
        onUp={(above) => router.dismissTo(folderPage(above))}
        onPlaces={() => router.dismissTo(allPlaces())}
      />
    </View>
  );
}

export function FolderScreen() {
  const spot = spotIn(useLocalSearchParams());
  const isWide = useHasDetails();
  return isWide || !spot ? <MoveBesidePlaces spot={spot} /> : <Folder spot={spot} />;
}
