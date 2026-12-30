import { t } from '@lingui/core/macro';
import type { AgentSession, AgentSite } from '@tsynapse/api';
import { Globe } from '@tamagui/lucide-icons';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { View } from 'tamagui';

import { ActionLine } from '@/components/action-line';

import { FoldedList } from '../folded-list';
import type { Glance } from '../glances/glance';

import { useCloseSite, useOpenSite, useSites } from './site-queries';

const limits = t`No camera, clipboard or other ports of localhost there.`;

type CloseButtonProps = {
  readonly sessionId: string;
  readonly port: number;
  readonly name: string;
};

function CloseButton({ sessionId, port, name }: CloseButtonProps) {
  const { mutate, isPending } = useCloseSite(sessionId, port);
  return (
    <Button
      look="outline"
      height="$true"
      px="$3"
      busy={isPending}
      aria-label={t`Close ${name} for every device`}
      onPress={() => mutate()}
    >
      {t`Close`}
    </Button>
  );
}

type SiteLineProps = {
  readonly sessionId: string;
  readonly site: AgentSite;
  readonly computer: string;
};

function SiteLine({ sessionId, site, computer }: SiteLineProps) {
  const { port, isOpen = false } = site;
  const { mutate, isPending } = useOpenSite(sessionId, port);
  const name = `localhost:${port.toString()}`;
  const detail = isOpen ? t`Runs on ${computer}, open for this device` : t`Runs on ${computer}`;
  return (
    <View px="$2" py="$1.5">
      <ActionLine title={name} detail={detail}>
        {isOpen ? <CloseButton sessionId={sessionId} port={port} name={name} /> : null}
        <Button
          look="outline"
          height="$true"
          px="$3"
          busy={isPending}
          aria-label={t`Open ${name}`}
          onPress={() => mutate('/')}
        >
          {t`Open`}
        </Button>
      </ActionLine>
      <Reveal open={isOpen} follows inGap="$1.5">
        <Text fontSize="$1" color="$textMuted">
          {limits}
        </Text>
      </Reveal>
    </View>
  );
}

type RunningSitesProps = { readonly session: AgentSession; readonly computer: string };

function RunningSites({ session, computer }: RunningSitesProps) {
  const sites = useSites(session);
  const count = sites.length;
  if (count === 0) return null;
  return (
    <FoldedList
      title={count > 1 ? t`${count} local addresses on ${computer}` : undefined}
      count={count}
      mayFold={false}
    >
      {sites.map((site) => (
        <SiteLine key={site.port} sessionId={session.id} site={site} computer={computer} />
      ))}
    </FoldedList>
  );
}

export function useSitesGlance({ session, computer }: RunningSitesProps): Glance | undefined {
  const [first, ...others] = useSites(session);
  if (!first) return undefined;
  const count = others.length + 1;
  return {
    name: 'sites',
    icon: Globe,
    count,
    words: count > 1 ? t`${count} addresses` : `localhost:${first.port.toString()}`,
    opened: <RunningSites session={session} computer={computer} />,
  };
}
