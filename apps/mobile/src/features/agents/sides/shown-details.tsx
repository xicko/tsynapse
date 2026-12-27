import { Swap } from '@tsynapse/ui';

import { useAddressHere } from '@/navigation/details/side';

import { sequenceOf } from '../agent-routes';
import { ApprovalPage } from '../approvals/approval-screen';
import { AgentBeside } from '../beside/agent-beside';
import { ConversationPage } from '../conversations/conversation-screen';
import { HelperPage } from '../helpers/helper-screen';
import { useShownAgents } from '../overview/use-shown-agents';
import { ProjectPage } from '../projects/project-screen';
import { PullPage } from '../pulls/pull-screen';
import { PullsPage } from '../pulls/pulls-screen';
import { SessionPage } from '../sessions/session-screen';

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
