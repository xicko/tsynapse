import { t } from '@lingui/core/macro';
import type { MockLocation } from '@tsynapse/api';
import { Pause, Play, Square } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { HowLong } from './how-long';
import { useChange, useStop } from './mock-location-queries';
import { followerOf, lengthOf, wayOf } from './movement';
import { PanelTitle } from './panel-title';
import { SpeedLine } from './speed-line';
import { toKmh, toMetersPerSecond } from './speeds';
import { lengthInWords } from './spans';
import { pointInWords } from './typed-point';

const aSecond = 1000;
const aMinute = 60 * aSecond;

type RunningPanelProps = {
  readonly name: string;
  readonly location: MockLocation;
  readonly clockAhead: number;
};

function titleOf({ state, isPaused, points }: MockLocation, isAtEnd: boolean): string {
  if (state === 'asked') return t`Waiting for the phone…`;
  if (points.length === 1) return t`Stays here`;
  if (isAtEnd) return t`Arrived`;
  return isPaused ? t`Paused` : t`On the way`;
}

export function useStarter({ startedBy }: MockLocation): string | undefined {
  const own = useDevices().data?.find(({ current }) => current)?.displayName;
  if (!startedBy || (startedBy.kind === 'device' && startedBy.name === own)) return undefined;
  return t`Started by ${startedBy.name}`;
}

export function RunningPanel({ name, location, clockAhead }: RunningPanelProps) {
  const { deviceId, state, points, repeat, metersPerSecond, isPaused, endsAt } = location;
  const now = useNow(aSecond) + clockAhead;
  const position = followerOf(location)(now);
  const change = useChange(deviceId);
  const stop = useStop(deviceId);
  const starter = useStarter(location);
  const [wished, setWished] = useState<number>();
  const isGoing = points.length > 1 && state === 'running';
  const isAtEnd = position?.isAtEnd === true;
  const [only] = points;
  const length = lengthInWords(lengthOf(wayOf(points, repeat)));
  const travelled = lengthInWords(position?.travelled ?? 0);
  const way = isGoing && !isAtEnd ? t`${travelled} of ${length}` : length;
  const place = points.length === 1 && only ? pointInWords(only) : way;
  const until = clockTime(Date.parse(endsAt) - clockAhead, now);

  return (
    <YStack gap="$3">
      <PanelTitle title={titleOf(location, isAtEnd)} detail={`${name} · ${place}`} about={starter}>
        <HowLong
          minutes={Math.max(1, Math.round((Date.parse(endsAt) - now) / aMinute))}
          shown={t`Until ${until}`}
          disabled={change.isPending}
          onChange={(minutes) => change.mutate({ minutes })}
        />
      </PanelTitle>
      <Reveal open={isGoing && !isAtEnd} inGap="$3">
        <SpeedLine
          kmh={wished ?? toKmh(metersPerSecond)}
          onChange={(kmh) => {
            setWished(kmh);
            change.mutate(
              { metersPerSecond: toMetersPerSecond(kmh) },
              { onSettled: () => setWished(undefined) },
            );
          }}
        />
      </Reveal>
      <XStack gap="$3">
        {isGoing && !isAtEnd ? (
          <Button
            flex={1}
            flexBasis={0}
            height="$8"
            icon={isPaused ? Play : Pause}
            busy={change.isPending && change.variables.isPaused !== undefined}
            onPress={() => change.mutate({ isPaused: !isPaused })}
          >
            {isPaused ? t`Go on` : t`Pause`}
          </Button>
        ) : null}
        <Button
          flex={1}
          flexBasis={0}
          look="primary"
          height="$8"
          icon={Square}
          busy={stop.isPending}
          onPress={() => stop.mutate()}
        >{t`Stop`}</Button>
      </XStack>
    </YStack>
  );
}
