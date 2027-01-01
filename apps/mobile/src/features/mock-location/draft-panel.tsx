import { t } from '@lingui/core/macro';
import {
  ArrowRight,
  Bike,
  CarFront,
  Footprints,
  Repeat as Again,
  Route as RouteIcon,
  Trash2,
  Undo2,
} from '@tamagui/lucide-icons';
import { Button, FadeIn, IconButton, Problem, Reveal, scale } from '@tsynapse/ui';
import { Segments } from '@tsynapse/ui/choices/segments';
import type { ReactElement } from 'react';
import { XStack, YStack } from 'tamagui';

import { drawOn, useDraft, type Draft } from './draft-store';
import { HowLong } from './how-long';
import type { Road } from './mock-location-queries';
import { lengthOf, wayOf, type Repeat } from './movement';
import { PanelTitle } from './panel-title';
import { SpeedLine } from './speed-line';
import { toMetersPerSecond, usualKmh, type Going } from './speeds';
import { lengthInWords, timeFor } from './spans';
import { pointInWords } from './typed-point';
import { ValueButton } from './value-button';

const icon = { size: scale.icon.standard } as const;

const ways: readonly { value: Going; label: string; icon: ReactElement }[] = [
  { value: 'foot', label: t`Walk`, icon: <Footprints {...icon} /> },
  { value: 'bike', label: t`Bike`, icon: <Bike {...icon} /> },
  { value: 'car', label: t`Car`, icon: <CarFront {...icon} /> },
];

const repeats: readonly { value: Repeat; label: string }[] = [
  { value: 'once', label: t`Once` },
  { value: 'loop', label: t`Loop` },
  { value: 'back-and-forth', label: t`Back and forth` },
];

const paths = [
  { value: 'straight', label: t`Straight` },
  { value: 'road', label: t`By road` },
] as const;

type DraftPanelProps = {
  readonly deviceId: string;
  readonly name: string;
  readonly road: Road;
  readonly isStarting: boolean;
  readonly onStart: () => void;
};

type Told = readonly [title: string, detail: string];

function titleOf(name: string, { points, chosen, repeat, kmh }: Draft, road: Road): Told {
  const [only] = points;
  if (chosen !== undefined) return [t`Point ${chosen + 1}`, t`Drag it to move it`];
  if (points.length === 1 && only) return [t`Stay here`, `${name} · ${pointInWords(only)}`];
  const meters = lengthOf(wayOf(road.points ?? points, repeat));
  const time = timeFor(meters, toMetersPerSecond(kmh));
  return [lengthInWords(meters), `${name} · ${time}`];
}

export function DraftPanel({ deviceId, name, road, isStarting, onStart }: DraftPanelProps) {
  const draft = useDraft(deviceId);
  const draw = drawOn(deviceId);
  const { points, past, chosen, going, kmh, followsRoads, repeat, minutes } = draft;
  const isRoute = points.length > 1;
  const [title, detail] = titleOf(name, draft, road);
  return (
    <YStack gap="$3">
      <PanelTitle title={title} detail={detail}>
        <IconButton label={t`Undo`} icon={Undo2} disabled={past.length === 0} onPress={draw.undo} />
        <IconButton
          label={chosen === undefined ? t`Remove all points` : t`Remove point ${chosen + 1}`}
          icon={Trash2}
          onPress={() => (chosen === undefined ? draw.clear() : draw.remove(chosen))}
        />
      </PanelTitle>
      <Reveal open={isRoute} inGap="$3">
        <YStack gap="$1">
          <Segments
            label={t`How it moves`}
            choices={ways}
            selected={going}
            onSelect={(value) => draw.wish({ going: value, kmh: usualKmh[value] })}
          />
          <SpeedLine tellsWhileTyped kmh={kmh} onChange={(value) => draw.wish({ kmh: value })} />
        </YStack>
      </Reveal>
      <XStack gap="$1" flexWrap="wrap" mx="$-2">
        <HowLong minutes={minutes} onChange={(value) => draw.wish({ minutes: value })} />
        {isRoute ? (
          <FadeIn>
            <XStack gap="$1" flexWrap="wrap">
              <ValueButton
                label={t`Path`}
                icon={followsRoads ? RouteIcon : ArrowRight}
                value={followsRoads ? 'road' : 'straight'}
                offers={paths}
                onChange={(value) => draw.wish({ followsRoads: value === 'road' })}
              />
              <ValueButton
                label={t`Repeat`}
                icon={Again}
                value={repeat}
                offers={repeats}
                onChange={(value) => draw.wish({ repeat: value })}
              />
            </XStack>
          </FadeIn>
        ) : null}
      </XStack>
      <Reveal open={road.problem !== undefined} inGap="$3">
        <Problem tone="warning">
          {road.problem && t`${road.problem} The phone goes straight instead.`}
        </Problem>
      </Reveal>
      <Button
        look="primary"
        height="$8"
        busy={isStarting}
        disabled={road.isSearching}
        onPress={onStart}
      >
        {t`Start`}
      </Button>
    </YStack>
  );
}
