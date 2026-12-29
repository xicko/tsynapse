import { t } from '@lingui/core/macro';
import { ArrowLeftRight } from '@tamagui/lucide-icons';
import { IconButton, showMenu } from '@tsynapse/ui';
import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useEffectEvent } from 'react';
import { View } from 'tamagui';

import { useHasDetails } from '@/navigation/layout-store';

import { FolderPane } from './folder-pane';
import { nameOfHost } from './host-name';
import { useHosts } from './hosts';
import { allPlaces, folderPage, spotIn, type Spot } from './spot';
import { useOtherPlaces } from './use-other-places';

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
  const name = host && nameOfHost(host);
  const others = useOtherPlaces(spot, name, (target) => router.push(folderPage(target)));
  const switchPlace =
    others.length === 0
      ? undefined
      : () => (
          <IconButton
            label={t`Other places`}
            icon={ArrowLeftRight}
            aria-haspopup="menu"
            onPress={(pressed) => showMenu(t`Other places`, others, pressed)}
          />
        );
  return (
    <View flex={1} bg="$background">
      <Stack.Screen options={{ ...(name ? { title: name } : {}), headerRight: switchPlace }} />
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
