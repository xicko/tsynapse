import { t } from '@lingui/core/macro';
import { ChoiceGroup, TextField } from '@tsynapse/ui';
import { Combobox } from '@tsynapse/ui/fields/combobox';
import { YStack } from 'tamagui';

import { isAboutHome, isAboutJob } from './rule-targets';
import type { TriggerKind } from './rule-words';
import { everywhere, noJobs, Nothing, type RuleFieldsProps } from './field-parts';

const triggers = [
  { value: 'home', label: t`My phone comes home` },
  { value: 'away', label: t`My phone leaves home` },
  { value: 'device-on', label: t`A device turns on` },
  { value: 'device-off', label: t`A device turns off` },
  { value: 'message', label: t`A message comes` },
  { value: 'problem', label: t`There is a problem` },
  { value: 'job-done', label: t`A job is done` },
  { value: 'job-failed', label: t`A job fails` },
  { value: 'agent-done', label: t`An agent is done` },
  { value: 'tag', label: t`An NFC tag is tapped` },
] as const satisfies readonly { readonly value: TriggerKind; readonly label: string }[];

const anyApp = 'any';

const whereOf = (trigger: TriggerKind) =>
  isAboutHome(trigger) ? 'home' : trigger === 'agent-done' ? 'agent' : 'device';

function MessageFields({ draft, problems, onChange }: Omit<RuleFieldsProps, 'targets'>) {
  const { app, onlyApp, words } = draft;
  return (
    <>
      {app ? (
        <ChoiceGroup
          label={t`From`}
          choices={[
            { value: app.id, label: app.name },
            { value: anyApp, label: t`Any app` },
          ]}
          selected={onlyApp ? app.id : anyApp}
          onSelect={(chosen) => onChange({ onlyApp: chosen !== anyApp }, 'trigger.words')}
        />
      ) : null}
      <TextField
        label={app && onlyApp ? t`With these words (optional)` : t`With these words`}
        placeholder={t`urgent`}
        hint={app ? undefined : t`For one app only, start from one of its notifications.`}
        value={words}
        error={problems['trigger.words']}
        maxLength={200}
        autoCapitalize="none"
        onChangeText={(typed) => onChange({ words: typed }, 'trigger.words')}
      />
    </>
  );
}

function DeviceField({ draft, targets, problems, onChange }: RuleFieldsProps) {
  const aboutHome = isAboutHome(draft.trigger);
  const choices = aboutHome ? targets.phones : targets.goOnAndOff;
  if (targets.areKnown && choices.length === 0) {
    return (
      <Nothing error={problems['trigger.deviceId']}>
        {t`No phone of yours is in the tailnet yet.`}
      </Nothing>
    );
  }
  return (
    <ChoiceGroup
      label={aboutHome ? t`Phone` : t`Device`}
      choices={choices}
      selected={draft.deviceId}
      error={problems['trigger.deviceId']}
      hint={
        draft.trigger === 'away' ? t`It counts after 3 minutes away from your Wi-Fi.` : undefined
      }
      onSelect={(deviceId) => onChange({ deviceId }, 'trigger.deviceId')}
    />
  );
}

function ProblemField({ draft, targets, problems, onChange }: RuleFieldsProps) {
  return (
    <Combobox
      label={t`Which problem`}
      value={draft.problem ?? everywhere}
      choices={[{ value: everywhere, label: t`Any problem` }, ...targets.problems]}
      busy={targets.problemsAreLoading}
      error={problems['trigger.problem']}
      hint={t`A problem that comes and goes counts once a day.`}
      onChange={(chosen) =>
        onChange({ problem: chosen === everywhere ? undefined : chosen }, 'trigger.problem')
      }
    />
  );
}

function JobField({ draft, targets, problems, onChange }: RuleFieldsProps) {
  if (targets.areKnown && targets.jobs.length === 0) {
    return <Nothing error={problems['trigger.jobId']}>{noJobs}</Nothing>;
  }
  return (
    <ChoiceGroup
      label={t`Job`}
      choices={targets.jobs}
      selected={draft.endedJob}
      error={problems['trigger.jobId']}
      hint={t`A health check counts when its result changes.`}
      onSelect={(endedJob) => onChange({ endedJob }, 'trigger.jobId')}
    />
  );
}

function AgentField({ draft, targets, problems, onChange }: RuleFieldsProps) {
  return (
    <ChoiceGroup
      label={t`Computer`}
      choices={[{ value: everywhere, label: t`Any computer` }, ...targets.agentComputers]}
      selected={draft.deviceId ?? everywhere}
      error={problems['trigger.deviceId']}
      hint={t`An agent that a job started does not count. Choose the job instead.`}
      onSelect={(chosen) =>
        onChange({ deviceId: chosen === everywhere ? undefined : chosen }, 'trigger.deviceId')
      }
    />
  );
}

function TagField({ draft, targets, problems, onChange }: RuleFieldsProps) {
  if (targets.tags?.length === 0) {
    return (
      <Nothing error={problems['trigger.tagId']}>
        {t`There is no tag yet. Make one on a phone first, under Settings, This phone, NFC tags.`}
      </Nothing>
    );
  }
  return (
    <ChoiceGroup
      label={t`Tag`}
      choices={targets.tags ?? []}
      selected={draft.tag}
      error={problems['trigger.tagId']}
      hint={t`What the tag does by itself stays.`}
      onSelect={(tag) => onChange({ tag }, 'trigger.tagId')}
    />
  );
}

function DetailFields(props: RuleFieldsProps) {
  const { trigger } = props.draft;
  if (trigger === 'message') return <MessageFields {...props} />;
  if (trigger === 'problem') return <ProblemField {...props} />;
  if (trigger === 'agent-done') return <AgentField {...props} />;
  if (trigger === 'tag') return <TagField {...props} />;
  return isAboutJob(trigger) ? <JobField {...props} /> : <DeviceField {...props} />;
}

export function TriggerFields(props: RuleFieldsProps) {
  const { draft, onChange } = props;
  const choose = (trigger: TriggerKind) =>
    onChange(
      {
        trigger,
        ...(whereOf(trigger) === whereOf(draft.trigger) ? {} : { deviceId: undefined }),
      },
      'trigger.deviceId',
      'trigger.words',
      'trigger.jobId',
      'trigger.tagId',
    );
  return (
    <YStack gap="$4">
      <ChoiceGroup label={t`When`} choices={triggers} selected={draft.trigger} onSelect={choose} />
      <DetailFields {...props} />
    </YStack>
  );
}
