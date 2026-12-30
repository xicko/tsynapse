import { t } from '@lingui/core/macro';
import { Group, ProgressBar, Row, Section, type MenuItem } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, YStack } from 'tamagui';

import { NotReady } from '@/features/nodes/not-ready';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { useExplorerOf, usePlaces } from './explorer-queries';
import { nameOfHost } from './host-name';
import { capability, notOffered, type Host, type Hosts } from './hosts';
import { factsOfPlace, hasFault, nameOfPlace, placeIcons, usedOf } from './place-words';
import type { Place } from './provider';
import type { Spot } from './spot';
import { useServerMenu } from './use-server-menu';

export const usualPlaces = 7;

type PlaceRowProps = {
  readonly place: Place;
  readonly shown: boolean | undefined;
  readonly actions: readonly MenuItem[];
  readonly onPress: () => void;
};

function PlaceRow({ place, shown, actions, onPress }: PlaceRowProps) {
  const name = nameOfPlace(place);
  const used = usedOf(place);
  const facts = factsOfPlace(place);
  const isFaulty = hasFault(place);
  return (
    <Row
      title={name}
      titleLines={1}
      icon={placeIcons[place.kind]}
      detail={isFaulty ? undefined : facts}
      problem={isFaulty ? facts : undefined}
      detailLines={1}
      shown={shown}
      actions={actions}
      trailing={null}
      onPress={onPress}
    >
      {used === undefined ? null : (
        <View pt="$1.5">
          <ProgressBar thin tone="quiet" label={t`Used space of ${name}`} percent={used} />
        </View>
      )}
    </Row>
  );
}

type PlacesProps = {
  readonly at: Spot | undefined;
  readonly onOpen: (spot: Spot) => void;
};

function PlacesOf({ host, at, onOpen }: PlacesProps & { readonly host: Host }) {
  const { deviceId } = host;
  const { servers } = useExplorerOf(deviceId);
  const menuOf = useServerMenu(deviceId);
  return (
    <Section label={nameOfHost(host)}>
      <QueryView
        query={usePlaces(deviceId)}
        fits="content"
        loading={t`Looking for its places…`}
        shape={<SkeletonGroup icon rows={usualPlaces} />}
        failed={t`Could not read its places`}
      >
        {(places) => (
          <Group>
            {places.map((place) => (
              <PlaceRow
                key={place.id}
                place={place}
                shown={at && at.deviceId === deviceId && at.placeId === place.id}
                actions={menuOf(place)}
                onPress={() => onOpen({ deviceId, placeId: place.id, path: '' })}
              />
            ))}
            {servers ? (
              <Row
                title={t`Add a server`}
                icon="add"
                trailing={null}
                onPress={() =>
                  void openSheet('server-sheet', { deviceId, computer: nameOfHost(host) })
                }
              />
            ) : null}
          </Group>
        )}
      </QueryView>
    </Section>
  );
}

type PlaceListProps = PlacesProps & { readonly hosts: Hosts };

export function PlaceList({ hosts: { open, away, waiting }, at, onOpen }: PlaceListProps) {
  return (
    <YStack gap="$4">
      {open.map((host) => (
        <PlacesOf key={host.deviceId} host={host} at={at} onOpen={onOpen} />
      ))}
      {away.length > 0 ? (
        <Section label={t`Not connected`}>
          <Group>
            {away.map((host) => (
              <Row
                key={host.deviceId}
                title={nameOfHost(host)}
                icon="computer"
                disabled
                trailing={null}
                onPress={() => undefined}
              />
            ))}
          </Group>
        </Section>
      ) : null}
      <NotReady
        label={t`Computers that do not show their files yet`}
        capability={capability}
        computers={waiting}
        notOffered={notOffered}
      />
    </YStack>
  );
}
