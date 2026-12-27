import { ChoiceGroup, MultiChoiceGroup, Reveal, TextField } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import type { RuleDraft, RuleField, RuleProblems } from './rule-draft';
import { isAboutHome, type RuleTargets } from './rule-targets';
import type { ActionKind, TriggerKind } from './rule-words';

const triggers = [
  { value: 'home', label: 'My phone comes home' },
  { value: 'away', label: 'My phone leaves home' },
  { value: 'device-on', label: 'A device goes on' },
  { value: 'device-off', label: 'A device goes off' },
] as const satisfies readonly { readonly value: TriggerKind; readonly label: string }[];

const deeds = [
  { value: 'wake', label: 'Wake a computer' },
  { value: 'run-job', label: 'Run a job' },
  { value: 'message', label: 'Send me a message' },
] as const satisfies readonly { readonly value: ActionKind; readonly label: string }[];

type RuleFieldsProps = {
  readonly draft: RuleDraft;
  readonly targets: RuleTargets;
  readonly problems: RuleProblems;
  readonly onChange: (part: Partial<RuleDraft>, ...fields: readonly RuleField[]) => void;
};

function Nothing({ children }: { readonly children: string }) {
  return (
    <Text fontSize="$3" color="$textMuted">
      {children}
    </Text>
  );
}

export function TriggerFields({ draft, targets, problems, onChange }: RuleFieldsProps) {
  const aboutHome = isAboutHome(draft.trigger);
  const choices = aboutHome ? targets.phones : targets.devices;
  const isEmpty = targets.areKnown && choices.length === 0;
  const choose = (trigger: TriggerKind) =>
    onChange(
      {
        trigger,
        ...(isAboutHome(trigger) === aboutHome ? {} : { deviceId: undefined }),
      },
      'trigger.deviceId',
    );
  return (
    <YStack gap="$4">
      <ChoiceGroup label="When" choices={triggers} selected={draft.trigger} onSelect={choose} />
      {isEmpty ? (
        <Nothing>No phone of yours is in the tailnet yet.</Nothing>
      ) : (
        <ChoiceGroup
          label={aboutHome ? 'Phone' : 'Device'}
          choices={choices}
          selected={draft.deviceId}
          error={problems['trigger.deviceId']}
          hint={
            draft.trigger === 'away' ? 'It counts after 3 minutes away from your Wi-Fi.' : undefined
          }
          onSelect={(deviceId) => onChange({ deviceId }, 'trigger.deviceId')}
        />
      )}
    </YStack>
  );
}

export function ActionFields({ draft, targets, problems, onChange }: RuleFieldsProps) {
  const { does, computers, jobs, text } = draft;
  const isKnown = targets.areKnown;
  return (
    <YStack gap="$4">
      <MultiChoiceGroup
        label="Do this"
        choices={deeds}
        selected={does}
        error={problems.actions}
        onChange={(chosen) => onChange({ does: chosen }, 'actions', 'computers', 'jobs', 'text')}
      />
      <Reveal open={does.includes('wake')} follows inGap="$4">
        {isKnown && targets.computers.length === 0 ? (
          <Nothing>No computer here can be woken. The computer of the hub always stays on.</Nothing>
        ) : (
          <MultiChoiceGroup
            label="Computers"
            choices={targets.computers}
            selected={computers}
            error={problems.computers}
            hint={targets.whyNot(computers) || undefined}
            onChange={(chosen) => onChange({ computers: chosen }, 'computers', 'actions')}
          />
        )}
      </Reveal>
      <Reveal open={does.includes('run-job')} follows inGap="$4">
        {isKnown && targets.jobs.length === 0 ? (
          <Nothing>There is no job yet. Make one under Jobs first.</Nothing>
        ) : (
          <MultiChoiceGroup
            label="Jobs"
            choices={targets.jobs}
            selected={jobs}
            error={problems.jobs}
            onChange={(chosen) => onChange({ jobs: chosen }, 'jobs', 'actions')}
          />
        )}
      </Reveal>
      <Reveal open={does.includes('message')} follows inGap="$4">
        <TextField
          label="Message"
          placeholder="Welcome home"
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
