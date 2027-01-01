import { t } from '@lingui/core/macro';
import type { GeoPoint, MockLocation } from '@tsynapse/api';
import { Maximize, Undo2 } from '@tamagui/lucide-icons';
import { FadeIn, IconButton, shadow, showToast, Swap, Text } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useDevice } from '@/features/devices/devices-queries';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { DraftPanel } from './draft-panel';
import { drawOn, mostPoints, useDraft } from './draft-store';
import { FailedPanel } from './failed-panel';
import { LocationMap } from './location-map';
import type { MapAim } from './map/map-types';
import { MapCredits } from './map-credits';
import { useMockLocation, useRoad, useStart } from './mock-location-queries';
import { OverMap, useRoom } from './over-map';
import { PhoneNews } from './phone-news';
import { PlaceSearch } from './place-search';
import { RunningPanel } from './running-panel';
import { toMetersPerSecond } from './speeds';
import { isUnanswered } from './unconfirmed';

const noPoints: readonly GeoPoint[] = [];

function isOn(location: MockLocation | undefined, now: number): location is MockLocation {
  if (!location || location.state === 'stopped' || location.points.length === 0) return false;
  return Date.parse(location.endsAt) > now;
}

type HintProps = { readonly deviceId: string; readonly name: string };

function Hint({ deviceId, name }: HintProps) {
  const { past } = useDraft(deviceId);
  return (
    <XStack items="center" gap="$2">
      <Text flex={1} color="$textMuted">{t`Press the map to choose where ${name} is.`}</Text>
      {past.length > 0 ? (
        <IconButton label={t`Undo`} icon={Undo2} onPress={drawOn(deviceId).undo} />
      ) : null}
    </XStack>
  );
}

export function MockLocationScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const device = useDevice(deviceId).data;
  const name = device?.displayName ?? t`the phone`;
  const query = useMockLocation(deviceId);
  useTellMissing(query, t`mock location`);
  const { data, dataUpdatedAt } = query;
  const clockAhead = data ? Date.parse(data.now) - dataUpdatedAt : 0;
  const now = useNow() + clockAhead;
  const draft = useDraft(deviceId);
  const draw = drawOn(deviceId);
  const road = useRoad(draft);
  const start = useStart(deviceId);
  const { isWide, room, measure } = useRoom();
  const [aim, setAim] = useState<MapAim>({ turn: 0, points: [] });

  const running = isOn(data, now) ? data : undefined;
  const goesOn = data && isUnanswered(data, now) ? data : undefined;
  const toStop = running?.state === 'failed' ? goesOn : (running ?? goesOn);
  const isDrawing = draft.points.length > 0 && !(running && draft.isSent);
  const shown = running && !isDrawing ? running : undefined;
  const points = isDrawing ? draft.points : noPoints;
  const line = shown ? shown.points : isDrawing ? road.points : noPoints;
  const everything = line ?? points;

  const lookAt = (wanted: readonly GeoPoint[]) =>
    setAim(({ turn }) => ({ turn: turn + 1, points: wanted }));
  const [seen, setSeen] = useState(false);
  if (shown && !seen) {
    setSeen(true);
    lookAt(shown.points);
  }

  const add = (point: GeoPoint) => {
    if (shown) draw.begin(point);
    else if (draft.points.length < mostPoints) draw.add(point);
    else showToast({ title: t`A route has at most ${mostPoints} points` });
  };
  const press = (point: GeoPoint) =>
    draft.chosen === undefined || !isDrawing ? add(point) : draw.choose(undefined);
  const find = (point: GeoPoint) => {
    add(point);
    lookAt([point]);
  };
  const begin = () =>
    start.mutate({
      points: road.points ?? draft.points,
      metersPerSecond: toMetersPerSecond(draft.kmh),
      repeat: draft.repeat,
      minutes: draft.minutes,
      drawn: draft.points,
    });

  const state = isDrawing
    ? 'drawing'
    : shown
      ? shown.state === 'failed'
        ? 'failed'
        : 'on'
      : 'empty';
  return (
    <KeyboardFrame>
      <View flex={1} bg="$background">
        <LocationMap
          room={room}
          aim={aim}
          points={points}
          chosen={draft.chosen}
          road={line}
          repeat={shown?.repeat ?? draft.repeat}
          movement={running?.state === 'running' ? running : undefined}
          clockAhead={clockAhead}
          onPress={press}
          onChoose={draw.choose}
          onMove={draw.move}
        />
        <OverMap
          isWide={isWide}
          onHeight={measure}
          search={<PlaceSearch onFound={find} />}
          credits={<MapCredits others={isDrawing || draft.isSent ? road.credit : []} />}
          action={
            everything.length > 1 ? (
              <FadeIn>
                <View rounded="$4" bg="$raised" boxShadow={shadow.raised}>
                  <IconButton
                    label={t`Show the whole route`}
                    icon={Maximize}
                    onPress={() => lookAt(everything)}
                  />
                </View>
              </FadeIn>
            ) : null
          }
          panel={
            <YStack gap="$3">
              <PhoneNews
                location={data}
                running={shown ? undefined : toStop}
                now={now}
                clockAhead={clockAhead}
              />
              <Swap at={state}>
                {isDrawing ? (
                  <DraftPanel
                    deviceId={deviceId}
                    name={name}
                    road={road}
                    isStarting={start.isPending}
                    onStart={begin}
                  />
                ) : shown?.state === 'failed' ? (
                  <FailedPanel
                    name={name}
                    location={shown}
                    isThisPhone={device?.current === true}
                  />
                ) : shown ? (
                  <RunningPanel name={name} location={shown} clockAhead={clockAhead} />
                ) : (
                  <Hint deviceId={deviceId} name={name} />
                )}
              </Swap>
            </YStack>
          }
        />
      </View>
    </KeyboardFrame>
  );
}
