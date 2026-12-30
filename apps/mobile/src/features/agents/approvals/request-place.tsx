import type { AgentApproval, AgentSession } from '@tsynapse/api';

import { PlainText } from '@/components/plain-text-view';

import { askingHelper } from '../helpers/helper-words';
import { providerName, workplaceName } from '../names';
import { useAskingWorker } from '../projects/project-queries';
import { sessionName } from '../session-name';

type RequestPlaceProps = {
  readonly approval: AgentApproval;
  readonly session: AgentSession;
  readonly computer: string;
};

export function RequestPlace({ approval, session, computer }: RequestPlaceProps) {
  const worker = useAskingWorker(approval);
  return (
    <PlainText fontSize="$2" color="$textMuted">
      {[
        ...worker,
        computer,
        workplaceName(session),
        providerName(session.provider),
        sessionName(session),
        ...(approval.helper ? [askingHelper(approval.helper)] : []),
      ].join(' · ')}
    </PlainText>
  );
}
