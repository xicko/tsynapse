import { t } from '@lingui/core/macro';
import type { AgentProvider, Node } from '@tsynapse/api';
import { RefreshCw } from '@tamagui/lucide-icons';
import { Button, EmptyState, Section, StatusDot, Text } from '@tsynapse/ui';
import { Accordion } from '@tsynapse/ui/show/accordion';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { ScrollView } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { whoIsOlder } from '../changes/change-queries';
import { providerName } from '../names';

import { ServerPart } from './server-part';
import {
  useChooseServers,
  useMcpServers,
  type ShownServer,
  type ShownServers,
} from './server-queries';
import { stateOf } from './server-words';

const tones = { ready: 'success', off: 'neutral', login: 'warning', failed: 'danger' } as const;

type ListProps = {
  readonly list: ShownServers;
  readonly place: AgentProvider;
  readonly computer: string;
};

function Servers({ list: { items, complete }, place, computer }: ListProps) {
  const { nodeId, name: provider } = place;
  const { mutate } = useChooseServers();
  const choose = (name: string, isOn: boolean) =>
    mutate({ nodeId, name: provider, enabled: { [name]: isOn } });
  if (items.length === 0) {
    return (
      <Text px="$1" fontSize="$2" color="$textMuted">
        {t`${{ providerName: providerName(provider) }} has no MCP servers here. One that you add to its settings on this computer appears here.`}
      </Text>
    );
  }
  const partOf = (server: ShownServer) => ({
    value: server.name,
    title: revealHidden(server.name),
    detail: stateOf(server),
    icon: <StatusDot tone={server.enabled ? tones[server.state] : 'neutral'} />,
    children: (
      <ServerPart server={server} onChoose={choose} provider={provider} computer={computer} />
    ),
  });
  return (
    <>
      <Accordion several parts={items.map(partOf)} />
      {complete ? null : (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {t`This computer has more servers than are listed here.`}
        </Text>
      )}
    </>
  );
}

type OfProviderProps = { readonly provider: AgentProvider; readonly computer: string };

function ServersOfProvider({ provider, computer }: OfProviderProps) {
  const query = useMcpServers(provider);
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const name = providerName(provider.name);
  const older = whoIsOlder(query.error);
  if (older) return <NeedsUpdate computer={older === 'hub' ? undefined : computer} />;
  return (
    <Section label={name}>
      <QueryView
        query={query}
        loading={t`Starting the servers of ${name} for a moment…`}
        shape={<SkeletonGroup detail={1} />}
        failed={t`Could not list the servers of ${name}`}
        fits="content"
      >
        {(list) => (
          <>
            <Servers list={list} place={provider} computer={computer} />
            <Button
              look="ghost"
              self="flex-start"
              icon={RefreshCw}
              busy={refreshing}
              onPress={refresh}
            >{t`Check again`}</Button>
          </>
        )}
      </QueryView>
    </Section>
  );
}

type ServersOfComputerProps = {
  readonly node: Node;
  readonly providers: readonly AgentProvider[];
};

export function ServersOfComputer({ node, providers }: ServersOfComputerProps) {
  const here = providers.filter(({ nodeId }) => nodeId === node.id);
  if (here.length === 0) {
    return (
      <EmptyState
        title={t`No agent installed`}
        message={t`Install Claude Code or Codex there and log in once.`}
      />
    );
  }
  return (
    <ScrollView>
      <PageColumn kind="text" pb={spaceBelow} pt={pageEdge} gap="$5">
        {here.map((provider) => (
          <ServersOfProvider key={provider.name} provider={provider} computer={node.displayName} />
        ))}
        <Text px="$1" fontSize="$2" color="$textMuted">
          {t`To look at them, each server is started once and ended again. Those of a project are never loaded.`}
        </Text>
      </PageColumn>
    </ScrollView>
  );
}
