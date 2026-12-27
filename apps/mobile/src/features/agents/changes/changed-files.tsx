import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { Fact } from '@/components/facts';

import { useFolderChanges } from './change-queries';
import { countOfFiles, filesText } from './counts';
import { obstacleText } from './obstacles';

export function ChangedFiles({ session }: { readonly session: AgentSession }) {
  const { data, isPending } = useFolderChanges(session);
  const text = () => {
    if (!data) return isPending ? '…' : t`Not known now`;
    if (data.obstacle) return obstacleText(data.obstacle).title;
    const count = countOfFiles(data);
    if (count === 0) return t`None`;
    const lines = `+${data.added.toLocaleString('en')} −${data.removed.toLocaleString('en')}`;
    return `${filesText(count)}, ${lines}`;
  };
  return (
    <Fact label={t`Changed`} icon="changed">
      {text()}
    </Fact>
  );
}
