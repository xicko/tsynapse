import { t } from '@lingui/core/macro';
import { ChoiceGroup, FieldNote, MultiChoiceGroup, Reveal, scale, TextField } from '@tsynapse/ui';
import { Combobox } from '@tsynapse/ui/fields/combobox';
import { YStack } from 'tamagui';

import { MultilineField } from '@/features/agents/multiline-field';

import type { RuleDraft, RuleField, RuleProblems } from './rule-draft';
import { isAboutHome, isAboutJob, type RuleTargets } from './rule-targets';
import type { ActionKind, TriggerKind } from './rule-words';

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

type RuleFieldsProps = {
  readonly draft: RuleDraft;
  readonly targets: RuleTargets;
  readonly problems: RuleProblems;
  readonly onChange: (part: Partial<RuleDraft>, ...fields: readonly RuleField[]) => void;
};

type NothingProps = { readonly error: string | undefined; readonly children: string };

function Nothing({ error, children }: NothingProps) {
  return <FieldNote hint={children} error={error && children} />;
}

const actionParts = ['computers', 'jobs', 'phones', 'page', 'screens', 'task', 'text'] as const;

const noJobs = t`There is no job yet. Make one under Schedules first.`;
const anyApp = 'any';
const everywhere = 'any';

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
