import type { AgentSession } from '@tsynapse/api';

import { folderName, providerName } from '../names';
import { PlainText } from '../text/plain-text-view';

type RequestPlaceProps = { readonly session: AgentSession; readonly computer: string };

export function RequestPlace({ session, computer }: RequestPlaceProps) {
  return (
    <PlainText fontSize="$2" color="$textMuted">
      {[
        computer,
        folderName(session.directory),
        providerName(session.provider),
        session.title,
      ].join(' · ')}
    </PlainText>
  );
}
