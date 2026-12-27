import { plural, t } from '@lingui/core/macro';
import type { Device, NotBackThing } from '@tsynapse/api';
import { Cog, Ellipsis, Play, Plug, SquareTerminal, X } from '@tamagui/lucide-icons';
import { type MenuItem, Reveal, Row, Section, showMenu, Text } from '@tsynapse/ui';
import { FirstRows } from '@tsynapse/ui/show/first-rows';

import { useBelongsHere, type WhenItComes } from '@/queries/arrives-together';
import { useTellMissing } from '@/queries/missing-parts';
import { sinceTime } from '@/time/format-time';

import { useIsOwn } from '../history/use-is-own';
import { isTooOld } from '../vitals/vital-queries';

import { useChooseNotBack, useNotBack } from './not-back-queries';

const fewThings = 5;
const icons = { service: Cog, tmux: SquareTerminal, port: Plug } as const;

function detailOf({ kind, port = 0, windows }: NotBackThing): string {
  if (kind === 'service') return t`Service`;
  if (kind === 'port') return t`Held port ${port}`;
  return plural(
    { count: windows.length },
    { 1: 'tmux session', one: 'tmux session, # window', other: 'tmux session, # windows' },
  );
}

type ThingRowProps = { readonly deviceId: string; readonly thing: NotBackThing };

function ThingRow({ deviceId, thing }: ThingRowProps) {
  const { choose, isPending } = useChooseNotBack(deviceId, thing);
  const start = { name: 'start', label: t`Start`, icon: Play, run: () => choose('start') };
  const actions: readonly MenuItem[] = [
    ...(thing.canStart ? [start] : []),
    { name: 'leave', label: t`Leave off`, icon: X, run: () => choose('leave') },
  ];
  return (
    <Row
      icon={icons[thing.kind]}
      title={thing.name}
      detail={detailOf(thing)}
      trailing={<Ellipsis size="$icon.standard" color="$textMuted" />}
      busy={isPending}
      actions={actions}
      onPress={(event) => showMenu(thing.name, actions, event)}
    />
  );
}

type NotBackSectionProps = {
  readonly device: Device;
  readonly now: number;
  readonly onlyIf?: WhenItComes;
};

export function NotBackSection({ device, now, onlyIf }: NotBackSectionProps) {
  const query = useNotBack(device.id);
  const { data, error } = query;
  const isOwn = useIsOwn(device);
  useTellMissing(query, t`what did not start again`, isOwn && !isTooOld(error));
  const items = isOwn ? (data?.items ?? []) : [];
  const belongsHere = useBelongsHere(items.length > 0, onlyIf);
  return (
    <Reveal open={belongsHere} inGap="$4">
      <Section label={t`Did not start again`}>
        <FirstRows items={items} few={fewThings}>
          {(thing) => <ThingRow key={thing.id} deviceId={device.id} thing={thing} />}
        </FirstRows>
        {data?.restartedAt ? (
          <Text px="$1" fontSize="$2" color="$textMuted">
            {t`Ran before the restart, ${{ sinceTime: sinceTime(data.restartedAt, now) }}.`}
          </Text>
        ) : null}
      </Section>
    </Reveal>
  );
}
