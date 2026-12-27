import type { AgentSession, AgentSite } from '@tsynapse/api';
import { Button, Reveal } from '@tsynapse/ui';
import { Text, View } from 'tamagui';

import { ActionLine } from '@/components/action-line';

import { FoldedList } from '../folded-list';

import { useCloseSite, useOpenSite, useSites } from './site-queries';

const limits = 'No camera, clipboard or other ports of localhost there.';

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
      aria-label={`Close ${name} for every device`}
      onPress={() => mutate()}
    >
      Close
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
  const place = `Runs on ${computer}`;
  return (
    <View px="$2" py="$1.5">
      <ActionLine title={name} detail={isOpen ? `${place}, open for this device` : place}>
        {isOpen ? <CloseButton sessionId={sessionId} port={port} name={name} /> : null}
        <Button
          look="outline"
          height="$true"
          px="$3"
          busy={isPending}
          aria-label={`Open ${name}`}
          onPress={() => mutate('/')}
        >
          Open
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

export function RunningSites({ session, computer }: RunningSitesProps) {
  const sites = useSites(session);
  const count = sites.length;
  return (
    <Reveal open={count > 0} appears follows inGap="$2">
      {count > 0 ? (
        <FoldedList
          title={count > 1 ? `${count.toString()} local addresses on ${computer}` : undefined}
          count={count}
        >
          {sites.map((site) => (
            <SiteLine key={site.port} sessionId={session.id} site={site} computer={computer} />
          ))}
        </FoldedList>
      ) : null}
    </Reveal>
  );
}
