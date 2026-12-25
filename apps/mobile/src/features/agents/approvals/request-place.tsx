import type { AgentApproval, AgentSession } from '@tsynapse/api';

import { askingHelper } from '../helpers/helper-words';
import { folderName, providerName } from '../names';
import { useAskingWorker } from '../projects/project-queries';
import { PlainText } from '../text/plain-text-view';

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
        folderName(session.directory),
        providerName(session.provider),
        session.title,
        ...(approval.helper ? [askingHelper(approval.helper)] : []),
      ].join(' · ')}
    </PlainText>
  );
}
