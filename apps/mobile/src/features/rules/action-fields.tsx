import { t } from '@lingui/core/macro';
import { ChoiceGroup, FieldNote, MultiChoiceGroup, Reveal, scale, TextField } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { MultilineField } from '@/features/agents/multiline-field';

import type { ActionKind } from './rule-words';
import { everywhere, noJobs, Nothing, type RuleFieldsProps } from './field-parts';

const deeds = [
  { value: 'wake', label: t`Wake a computer` },
  { value: 'run-job', label: t`Run a job` },
  { value: 'message', label: t`Send me a message` },
  { value: 'ring', label: t`Ring a phone` },
  { value: 'start-agent', label: t`Start an agent` },
  { value: 'send-page', label: t`Send a page to a computer` },
  { value: 'pause-agents', label: t`Pause all agents` },
  { value: 'resume-agents', label: t`Let all agents continue` },
] as const satisfies readonly { readonly value: ActionKind; readonly label: string }[];

const actionParts = ['computers', 'jobs', 'phones', 'page', 'screens', 'task', 'text'] as const;

function PageFields({ draft, targets, problems, onChange }: RuleFieldsProps) {
  if (targets.screensAreKnown && targets.screens.length === 0) {
    return (
      <Nothing error={problems.screens}>
        {t`No computer shows messages yet. Open the tsynapse app on one first.`}
      </Nothing>
    );
  }
  return (
    <YStack gap="$4">
      <TextField
        label={t`Page`}
        placeholder="https://example.com"
        value={draft.page}
        error={problems.page}
        maxLength={2000}
        inputMode="url"
        autoCapitalize="none"
        autoCorrect={false}
        autoComplete="off"
        onChangeText={(page) => onChange({ page }, 'page')}
      />
      <MultiChoiceGroup
        label={t`To`}
        choices={targets.screens}
        selected={draft.screens}
        error={problems.screens}
        hint={t`Press the message there to open it.`}
        onChange={(screens) => onChange({ screens }, 'screens', 'actions')}
      />
    </YStack>
  );
}

function TaskFields({ draft, targets, problems, onChange }: RuleFieldsProps) {
  return (
    <YStack gap="$4">
      <MultilineField
        label={t`What should it do?`}
        placeholder={t`See what fills the disk`}
        value={draft.task}
        error={problems.task}
        maxLength={2000}
        minH={scale.size[11]}
        mostLines={8}
        onChangeText={(task) => onChange({ task }, 'task')}
      />
      {targets.agentsAreKnown && targets.agentComputers.length === 0 ? (
        <FieldNote hint={t`No computer runs agents yet. Until one does, this rule starts none.`} />
      ) : (
        <ChoiceGroup
          label={t`On`}
          choices={[{ value: everywhere, label: t`The hub chooses` }, ...targets.agentComputers]}
          selected={draft.agentOn ?? everywhere}
          hint={t`It is told what happened, and asks you before it does something.`}
          onSelect={(chosen) =>
            onChange({ agentOn: chosen === everywhere ? undefined : chosen }, 'task')
          }
        />
      )}
    </YStack>
  );
}

export function ActionFields({ draft, targets, problems, onChange }: RuleFieldsProps) {
  const { does, computers, jobs, phones, text } = draft;
  const isKnown = targets.areKnown;
  return (
    <YStack gap="$4">
      <MultiChoiceGroup
        label={t`Do this`}
        choices={deeds}
        selected={does}
        error={problems.actions}
        onChange={(chosen) => onChange({ does: chosen }, 'actions', ...actionParts)}
      />
      <Reveal open={does.includes('wake')} follows inGap="$4">
        {isKnown && targets.computers.length === 0 ? (
          <Nothing error={problems.computers}>
            {t`No computer here can be woken. The computer of the hub always stays on.`}
          </Nothing>
        ) : (
          <MultiChoiceGroup
            label={t`Computers`}
            choices={targets.computers}
            selected={computers}
            error={problems.computers}
            hint={targets.aboutWaking(computers)}
            onChange={(chosen) => onChange({ computers: chosen }, 'computers', 'actions')}
          />
        )}
      </Reveal>
      <Reveal open={does.includes('run-job')} follows inGap="$4">
        {isKnown && targets.jobs.length === 0 ? (
          <Nothing error={problems.jobs}>{noJobs}</Nothing>
        ) : (
          <MultiChoiceGroup
            label={t`Jobs`}
            choices={targets.jobs}
            selected={jobs}
            error={problems.jobs}
            onChange={(chosen) => onChange({ jobs: chosen }, 'jobs', 'actions')}
          />
        )}
      </Reveal>
      <Reveal open={does.includes('ring')} follows inGap="$4">
        {isKnown && targets.ringing.length === 0 ? (
          <Nothing error={problems.phones}>
            {t`Only a phone with Android and the tsynapse app can ring.`}
          </Nothing>
        ) : (
          <MultiChoiceGroup
            label={t`Phones`}
            choices={targets.ringing}
            selected={phones}
            error={problems.phones}
            hint={targets.aboutRinging}
            onChange={(chosen) => onChange({ phones: chosen }, 'phones', 'actions')}
          />
        )}
      </Reveal>
      <Reveal open={does.includes('send-page')} follows inGap="$4">
        <PageFields draft={draft} targets={targets} problems={problems} onChange={onChange} />
      </Reveal>
      <Reveal open={does.includes('start-agent')} follows inGap="$4">
        <TaskFields draft={draft} targets={targets} problems={problems} onChange={onChange} />
      </Reveal>
      <Reveal open={does.includes('message')} follows inGap="$4">
        <TextField
          label={t`Message`}
          placeholder={t`Welcome home`}
          value={text}
          error={problems.text}
          maxLength={500}
          autoCapitalize="sentences"
          onChangeText={(typed) => onChange({ text: typed }, 'text')}
        />
      </Reveal>
    </YStack>
  );
}
