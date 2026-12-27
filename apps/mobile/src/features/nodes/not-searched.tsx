import { t } from '@lingui/core/macro';
import { Power } from '@tamagui/lucide-icons';
import {
  Button,
  Card,
  endGoesBelow,
  Name,
  PlatformIcon,
  Reveal,
  Section,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { useWakeThen } from '@/features/devices/waking/use-wake-then';
import { WakingNote } from '@/features/devices/waking/waking-note';
import type { Obstacle } from './capabilities';
import type { Host } from '@/features/terminals/hosts';

const inSentences = (parts: readonly (string | undefined)[]) =>
  parts
    .filter(Boolean)
    .map((part) => part?.replace(/\.$/, ''))
    .join('. ');

function whyNot({ title, help }: Obstacle, outlook: string | undefined): string {
  return `${inSentences([title, help, outlook])}.`;
}

type OffComputerProps = {
  readonly host: Host;
  readonly outlook: string | undefined;
  readonly awaited: boolean;
  readonly here: boolean;
};

function OffComputer({ host, outlook, awaited, here }: OffComputerProps) {
  const { node, obstacle, sleeps = false } = host;
  const waking = useWakeThen({
    computers: [node.id],
    isReady: () => obstacle === undefined,
    about: node.id,
    here,
    then: t`Then it is searched.`,
  });
  const isOff = sleeps || awaited || waking.waiting;
  const said = !isOff && obstacle ? whyNot(obstacle, outlook) : inSentences([t`Off`, outlook]);
  return (
    <Card p="$3">
      <XStack {...endGoesBelow} columnGap="$3" items="center">
        <PlatformIcon platform={node.os} />
        <YStack {...textBeforeAnEnd()}>
          <Name fontWeight="600" lines={1}>
            {node.displayName}
          </Name>
          <PlainText fontSize="$2" color="$textMuted">
            {said}
          </PlainText>
        </YStack>
        {isOff ? (
          <Button
            icon={Power}
            busy={awaited || waking.waiting || waking.open}
            aria-label={t`Wake ${{ displayName: node.displayName }}`}
            onPress={waking.begin}
          >{t`Wake`}</Button>
        ) : null}
      </XStack>
      <WakingNote waking={awaited ? { ...waking, note: undefined } : waking} />
    </Card>
  );
}

type NotSearchedProps = { readonly hosts: readonly Host[]; readonly here: boolean };

export function NotSearched({ hosts, here }: NotSearchedProps) {
  const { outlookOf } = useSleepers();
  const off = hosts.filter(({ obstacle }) => obstacle !== undefined);
  const sleeping = hosts.filter(({ sleeps }) => sleeps);
  const all = useWakeThen({
    computers: sleeping.map(({ node }) => node.id),
    isReady: (id) => !off.some(({ node }) => node.id === id),
    about: 'all',
    here,
    then: t`Each one is searched as soon as it is on.`,
  });
  return (
    <Reveal open={off.length > 0} inGap="$5">
      <Section label={t`Not searched`}>
        <Reveal open={sleeping.length > 1 || all.waiting} inGap="$2">
          <YStack gap="$2">
            <Button
              look="outline"
              self="flex-start"
              icon={Power}
              busy={all.waiting}
              onPress={all.begin}
            >{t`Wake all`}</Button>
            <WakingNote waking={all} />
          </YStack>
        </Reveal>
        {hosts.map((host) => (
          <Reveal key={host.node.id} open={host.obstacle !== undefined} follows inGap="$2">
            <OffComputer
              host={host}
              outlook={outlookOf(host.node.id)}
              awaited={all.waiting && all.ids.includes(host.node.id)}
              here={here}
            />
          </Reveal>
        ))}
      </Section>
    </Reveal>
  );
}
