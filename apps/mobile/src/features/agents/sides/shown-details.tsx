import { Swap } from '@tsynapse/ui';

import { useAddressHere } from '@/navigation/details/side';

import { sequenceOf } from '../agent-routes';
import { AgentBeside } from '../beside/agent-beside';
import { useShownAgents } from '../overview/use-shown-agents';
import {
  ApprovalPage,
  ConversationPage,
  HelperPage,
  ProjectPage,
  PullPage,
  PullsPage,
  SessionPage,
} from './detail-pages';

type DetailsProps = { readonly shown: string; readonly requestId: string | undefined };

function Details({ shown, requestId }: DetailsProps) {
  const at = sequenceOf(useAddressHere()['at']);
  if (shown === requestId) return <ApprovalPage approvalId={shown} />;
  const [kind, first = '', second = ''] = shown.split(' ');
  if (kind === 'pull') return <PullPage projectId={first} number={Number(second)} />;
  if (kind === 'project') return <ProjectPage projectId={first} />;
  if (kind === 'conversation') {
    return <ConversationPage nodeId={first} conversationId={second} at={at} />;
  }
  if (kind === 'pulls') return <PullsPage projectId={first} />;
  const isHelper = kind === 'helper';
  return (
    <AgentBeside sessionId={isHelper ? first : shown}>
      {isHelper ? (
        <HelperPage sessionId={first} helperId={second} />
      ) : (
        <SessionPage sessionId={shown} />
      )}
    </AgentBeside>
  );
}

export function ShownDetails() {
  const { requests, details = '' } = useShownAgents();
  return (
    <Swap quick at={details} style={{ flex: 1 }}>
      {details ? <Details shown={details} requestId={requests.shown} /> : null}
    </Swap>
  );
}
