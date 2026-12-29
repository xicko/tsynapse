import { t } from '@lingui/core/macro';
import { Section } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';
import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { FirstComputer } from '@/features/nodes/first-computer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { HowToOffer } from '@/features/nodes/unusable-computer';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';

import { canOpenHere, type OpenTerminal } from './here/shells-here';
import { hostsOf, newestFirst, notOffered, phonesToOpen } from './hosts';
import { usePlaceName } from './places';
import { OpenButton, StartRow } from './start-row';
import { TerminalRow } from './terminal-row';
import { TmuxList } from './tmux/tmux-list';
import type { SeenTmuxSession } from './tmux/tmux-queries';

export type TerminalTitles = Readonly<Record<string, string>>;

type TerminalChoicesProps = {
  readonly terminals: readonly OpenTerminal[];
  readonly titles: TerminalTitles;
  readonly activeId?: string | undefined;
  readonly openingOn?: string | undefined;
  readonly here: boolean;
  readonly tmuxSessions: readonly SeenTmuxSession[];
  readonly openingTmux?: string | undefined;
  readonly onShow: (terminalId: string) => void;
  readonly onClosed: (terminalId: string) => void;
  readonly onOpen: (nodeId: string) => void;
  readonly onChooseFolder: (nodeId: string) => void;
  readonly onOpenHere: () => void;
  readonly onOpenPhone: (deviceId: string) => void;
  readonly onOpenTmux: (session: SeenTmuxSession) => void;
};

const thisPhone = { id: 'app', os: 'android', displayName: t`This phone` };

type PlacesProps = { readonly alone: boolean; readonly children: ReactNode };

function Places({ alone, children }: PlacesProps) {
  if (!alone) return <YStack gap="$2">{children}</YStack>;
  return <Section label={t`Open a new one on`}>{children}</Section>;
}

export function TerminalChoices({
  terminals,
  titles,
  activeId,
  openingOn,
  here,
  tmuxSessions,
  openingTmux,
  onShow,
  onClosed,
  onOpen,
  onChooseFolder,
  onOpenHere,
  onOpenPhone,
  onOpenTmux,
}: TerminalChoicesProps) {
  const nameOfPlace = usePlaceName();
  const sleepers = useSleepers();
  const devices = useDevices();
  useTellMissing(devices, t`devices`);
  const phones = phonesToOpen(devices.data ?? []);
  const shown = new Set(terminals.map(({ tmux }) => tmux?.sessionId));
  const notShown = tmuxSessions.filter(({ id }) => !shown.has(id));
  const isHere = canOpenHere();
  const computers = (
    <QueryView
      query={useNodes()}
      loading={t`Looking for your computers…`}
      failed={t`Could not load your computers`}
      fits="content"
    >
      {(nodes) => {
        if (nodes.length === 0) {
          return <FirstComputer message={t`Open a shell on any of your computers from here.`} />;
        }
        const hosts = hostsOf(nodes, sleepers.mayWake);
        return (
          <Places alone={!isHere}>
            {hosts.map((host) => (
              <View key={host.node.id}>
                <StartRow
                  host={host}
                  busy={openingOn === host.node.id}
                  here={here}
                  outlook={sleepers.outlookOf(host.node.id)}
                  onOpen={() => onOpen(host.node.id)}
                  onChooseFolder={() => onChooseFolder(host.node.id)}
                />
                <TmuxList
                  sessions={notShown.filter(({ nodeId }) => nodeId === host.node.id)}
                  computer={host.node.displayName}
                  openingId={openingTmux}
                  onOpen={onOpenTmux}
                />
              </View>
            ))}
            {phones.map((phone) => (
              <XStack key={phone.id}>
                <OpenButton
                  on={phone}
                  busy={openingOn === phone.id}
                  onOpen={() => onOpenPhone(phone.id)}
                />
              </XStack>
            ))}
            <HowToOffer offers={hosts} notOffered={notOffered} />
          </Places>
        );
      }}
    </QueryView>
  );
  return (
    <YStack gap="$5">
      {terminals.length > 0 ? (
        <Section label={t`Open terminals`}>
          {newestFirst(terminals).map((terminal) => (
            <TerminalRow
              key={terminal.id}
              terminal={terminal}
              computer={nameOfPlace(terminal)}
              title={titles[terminal.id] ?? ''}
              active={terminal.id === activeId}
              onShow={() => onShow(terminal.id)}
              onClosed={() => onClosed(terminal.id)}
            />
          ))}
        </Section>
      ) : null}
      {isHere ? (
        <Places alone>
          <XStack>
            <OpenButton on={thisPhone} busy={openingOn === 'app'} onOpen={onOpenHere} />
          </XStack>
          {computers}
        </Places>
      ) : (
        computers
      )}
    </YStack>
  );
}
