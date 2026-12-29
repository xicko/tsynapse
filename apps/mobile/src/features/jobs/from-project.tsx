import { t } from '@lingui/core/macro';
import { useQuery } from '@tanstack/react-query';
import type { Node, TerminalProjectList } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Combobox } from '@tsynapse/ui/fields/combobox';

import { revealHidden } from '@/components/plain-text';
import { lastPart } from '@/features/agents/unpushed/unpushed-words';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useItemsOf } from '@/queries/items-of';

import type { JobDraft, JobField } from './job-draft';
import { jobKeys } from './keys';

const readAgainAfter = 60_000;
const longestName = 100;

const commandsIn = ({ items }: TerminalProjectList) =>
  items.flatMap(({ folder, tasks }) =>
    tasks.map(({ name, line, does = '' }) => ({
      value: `${folder}\n${line}`,
      label: name,
      detail: revealHidden([lastPart(folder), does || line].join(' · ')),
      foundBy: line,
      name: revealHidden(`${lastPart(folder)}: ${name}`).slice(0, longestName),
      part: { line, folder, does },
    })),
  );

function useProjectCommands(nodeId: Node['id'] | undefined) {
  const { api } = useHub();
  return useQuery({
    queryKey: jobKeys.projects(nodeId ?? ''),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/terminal-projects', { params: { query: { nodeId: nodeId ?? '' } }, signal }),
      ),
    enabled: nodeId !== undefined,
    staleTime: readAgainAfter,
    retry: false,
    select: commandsIn,
  });
}

type FromProjectProps = {
  readonly draft: JobDraft;
  readonly onChange: (part: Partial<JobDraft>, ...fields: readonly JobField[]) => void;
};

export function FromProject({ draft, onChange }: FromProjectProps) {
  const commands = useItemsOf(useProjectCommands(draft.nodeId), t`commands`);
  const chosen = commands.find(({ value }) => value === `${draft.folder}\n${draft.line}`);
  const choose = (wanted: string | undefined) => {
    const found = commands.find(({ value }) => value === wanted);
    if (!found) return;
    const isOwnName = draft.name.trim() !== '' && draft.name !== chosen?.name;
    onChange(
      {
        ...found.part,
        ...(isOwnName ? {} : { name: found.name }),
        icon: undefined,
        asksFirst: undefined,
      },
      'name',
      'parameters.command.line',
      'parameters.command.folder',
    );
  };
  return (
    <Reveal open={commands.length > 0} inGap="$4">
      <Combobox
        label={t`From a project`}
        searchLabel={t`Command or project`}
        nothing={t`Choose a command`}
        value={chosen?.value}
        choices={commands}
        onChange={choose}
      />
    </Reveal>
  );
}
