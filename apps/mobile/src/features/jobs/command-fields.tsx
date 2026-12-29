import { t } from '@lingui/core/macro';
import { ChevronRight } from '@tamagui/lucide-icons';
import {
  FieldNote,
  Group,
  Row,
  scale,
  Section,
  showMenu,
  SwitchRow,
  TextField,
} from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { TextBox } from '@tsynapse/ui/fields/text-box';
import { useEffect } from 'react';

import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { FolderCompletion } from '@/features/terminals/known-folders';
import { useTellMissing } from '@/queries/missing-parts';

import { commandIcons, guessIcon, iconNames } from './commands';
import { FromProject } from './from-project';
import { fieldLabels, mayEndSomething, type JobDraft, type JobProblems } from './job-draft';

type CommandFieldsProps = {
  readonly draft: JobDraft;
  readonly problems: JobProblems;
  readonly computerIsGiven: boolean;
  readonly isNew: boolean;
  readonly onChange: (part: Partial<JobDraft>, ...fields: readonly (keyof JobProblems)[]) => void;
};

const noComputer = t`There is no computer yet. Add one under Devices first.`;
const noneAllowed = t`No computer may run commands yet. Allow a terminal in the settings of one, under Devices.`;

const plainTyping = {
  autoCapitalize: 'none',
  autoCorrect: false,
  autoComplete: 'off',
  spellCheck: false,
} as const;

function Computers({
  draft: { nodeId },
  problems,
  onChange,
}: Omit<CommandFieldsProps, 'computerIsGiven' | 'isNew'>) {
  const nodes = useNodes();
  useTellMissing(nodes, t`computers`);
  const { mayWake } = useSleepers();
  const hosts = hostsOf(nodes.data ?? [], mayWake);
  const usable = hosts.filter(
    ({ obstacle, sleeps, node }) => !obstacle || sleeps || node.id === nodeId,
  );
  const only = usable.length === 1 ? usable[0]?.node.id : undefined;
  useEffect(() => {
    if (only && !nodeId) onChange({ nodeId: only }, 'parameters.command.nodeId');
  }, [only, nodeId, onChange]);
  if (nodes.data && usable.length === 0) {
    const error = problems['parameters.command.nodeId'];
    const reason = hosts.length === 0 ? noComputer : noneAllowed;
    return <FieldNote hint={reason} error={error && reason} />;
  }
  const label = fieldLabels['parameters.command.nodeId'];
  return (
    <Section label={label}>
      <ChoiceList
        label={label}
        choices={usable.map(({ node, sleeps }) => ({
          value: node.id,
          label: node.displayName,
          explanation: sleeps ? t`It sleeps` : undefined,
        }))}
        selected={nodeId}
        error={problems['parameters.command.nodeId']}
        onSelect={(chosen) => onChange({ nodeId: chosen }, 'parameters.command.nodeId')}
      />
    </Section>
  );
}

function IconRow({ draft, onChange }: Pick<CommandFieldsProps, 'draft' | 'onChange'>) {
  const name = draft.icon ?? guessIcon(draft.line);
  const { icon, label } = commandIcons[name];
  return (
    <Row
      title={t`Icon`}
      detail={label}
      icon={icon}
      trailing={<ChevronRight size="$icon.standard" color="$textMuted" />}
      onPress={(event) =>
        showMenu(
          t`Icon`,
          iconNames.map((one) => ({
            name: one,
            label: commandIcons[one].label,
            icon: commandIcons[one].icon,
            chosen: one === name,
            run: () => onChange({ icon: one }),
          })),
          event,
        )
      }
    />
  );
}

export function CommandFields({
  draft,
  problems,
  computerIsGiven,
  isNew,
  onChange,
}: CommandFieldsProps) {
  const { nodeId, folder, line, asksFirst } = draft;
  const isGuess = asksFirst === undefined && mayEndSomething(draft);
  return (
    <>
      {computerIsGiven ? null : <Computers draft={draft} problems={problems} onChange={onChange} />}
      {isNew ? <FromProject draft={draft} onChange={onChange} /> : null}
      <TextBox
        {...plainTyping}
        label={fieldLabels['parameters.command.line']}
        placeholder="docker compose restart web"
        error={problems['parameters.command.line']}
        minH={scale.size[10]}
        mostLines={8}
        maxLength={4000}
        value={line}
        onChangeText={(text) => onChange({ line: text, does: '' }, 'parameters.command.line')}
      />
      <TextField
        {...plainTyping}
        label={fieldLabels['parameters.command.folder']}
        placeholder="~"
        error={problems['parameters.command.folder']}
        maxLength={1000}
        value={folder}
        onChangeText={(text) => onChange({ folder: text }, 'parameters.command.folder')}
      />
      {nodeId && folder.trim() ? (
        <FolderCompletion
          nodeId={nodeId}
          typed={folder}
          onPick={(picked) => onChange({ folder: picked }, 'parameters.command.folder')}
        />
      ) : null}
      <Group>
        <IconRow draft={draft} onChange={onChange} />
        <SwitchRow
          label={t`Ask before it runs`}
          icon="question"
          hint={isGuess ? t`It may end or delete something` : undefined}
          value={asksFirst ?? isGuess}
          onChange={(wanted) => onChange({ asksFirst: wanted })}
        />
      </Group>
    </>
  );
}
