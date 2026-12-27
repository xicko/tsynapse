import type { Device, NotBackThing } from '@tsynapse/api';
import { Cog, MoreHorizontal, Play, Plug, SquareTerminal, X } from '@tamagui/lucide-icons';
import { type MenuItem, Reveal, Row, Section, showMenu, Text } from '@tsynapse/ui';
import { FirstRows } from '@tsynapse/ui/show/first-rows';

import { sinceTime } from '@/time/format-time';

import { useIsOwn } from '../history/use-is-own';

import { useChooseNotBack, useNotBack } from './not-back-queries';

const fewThings = 5;
const icons = { service: Cog, tmux: SquareTerminal, port: Plug } as const;

function detailOf({ kind, port, windows }: NotBackThing): string {
  if (kind === 'service') return 'Service';
  if (kind === 'port') return `Held port ${port}`;
  return windows.length === 1 ? 'tmux session' : `tmux session, ${windows.length} windows`;
}

type ThingRowProps = { readonly deviceId: string; readonly thing: NotBackThing };

function ThingRow({ deviceId, thing }: ThingRowProps) {
  const { choose, isPending } = useChooseNotBack(deviceId, thing);
  const start = { name: 'start', label: 'Start', icon: Play, run: () => choose('start') };
  const actions: readonly MenuItem[] = [
    ...(thing.canStart ? [start] : []),
    { name: 'leave', label: 'Leave off', icon: X, run: () => choose('leave') },
  ];
  return (
    <Row
      icon={icons[thing.kind]}
      title={thing.name}
      detail={detailOf(thing)}
      trailing={<MoreHorizontal size="$icon.standard" color="$textMuted" />}
      busy={isPending}
      actions={actions}
      onPress={(event) => showMenu(thing.name, actions, event)}
    />
  );
}

type NotBackSectionProps = { readonly device: Device; readonly now: number };

export function NotBackSection({ device, now }: NotBackSectionProps) {
  const { data } = useNotBack(device.id);
  const isOwn = useIsOwn(device);
  const items = isOwn ? (data?.items ?? []) : [];
  return (
    <Reveal open={items.length > 0} inGap="$4">
      <Section label="Did not come back">
        <FirstRows items={items} few={fewThings}>
          {(thing) => <ThingRow key={thing.id} deviceId={device.id} thing={thing} />}
        </FirstRows>
        {data?.restartedAt ? (
          <Text px="$1" fontSize="$2" color="$textMuted">
            {`Ran before the restart, ${sinceTime(data.restartedAt, now)}.`}
          </Text>
        ) : null}
      </Section>
    </Reveal>
  );
}
