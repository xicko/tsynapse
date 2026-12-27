import type { AgentSession } from '@tsynapse/api';

import { Fact } from '@/components/facts';

export function FolderFact({ session }: { readonly session: AgentSession }) {
  if (session.question)
    return (
      <Fact label="Folder" icon="folder">
        An empty one, made for this question
      </Fact>
    );
  return (
    <Fact label="Folder" icon="folder" code>
      {session.directory}
    </Fact>
  );
}
