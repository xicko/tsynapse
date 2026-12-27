import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { Fact } from '@/components/facts';

export function FolderFact({ session }: { readonly session: AgentSession }) {
  if (session.question)
    return <Fact label={t`Folder`} icon="folder">{t`An empty one, made for this question`}</Fact>;
  return (
    <Fact label={t`Folder`} icon="folder" code>
      {session.directory}
    </Fact>
  );
}
