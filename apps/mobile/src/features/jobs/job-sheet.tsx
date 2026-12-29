import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';

import {
  BottomSheet,
  ChoiceGroup,
  Reveal,
  SmoothHeight,
  Swap,
  Text,
  TextField,
} from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { router } from 'expo-router';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { timeHereAndIn } from '@/time/format-time';
import { useItemsOf } from '@/queries/items-of';

import { useDevices } from '../devices/devices-queries';
import { canWakeLater } from '../later/can-wake-later';
import { WakeFirst } from '../later/wake-first';
import { startHref } from '../agents/agent-routes';

import {
  changesOf,
  checkDraft,
  draftOf,
  fieldLabels,
  fieldsWithoutTime,
  jobFields,
  newDraft,
  type JobDraft,
  type JobField,
} from './job-draft';
import { jobKinds, kindLabel } from './job-text';
import { useChangeJob, useCreateJob } from './jobs-queries';
import { KindFields } from './kind-fields';
import { describeSchedule, toExpression } from './schedule/schedule';
import { ScheduleFields } from './schedule/schedule-fields';
import { TimeZoneField } from './time-zone-field';
import { WhenAway } from './when-away';

const sheetId = 'job-sheet';

export type JobRequest = { readonly job: Job } | { readonly commandOn: string };

const starts = [
  { value: 'pressed', label: t`When I press it` },
  { value: 'timed', label: t`At a time` },
] as const;

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'job-sheet': SheetDefinition<{ payload: JobRequest | undefined }>;
  }
}

function nextOf({ nextRunAt, timeZone, waitsForYes }: Job): string | undefined {
  if (waitsForYes) return t`It runs after a phone or tablet allows it.`;
  if (!nextRunAt) return undefined;
  const time = timeHereAndIn(nextRunAt, timeZone, Date.now());
  return t`Next run: ${time}`;
}

function summary({ schedule, timeZone }: JobDraft): string | undefined {
  const result = toExpression(schedule);
  const zone = timeZone.trim();
  if ('problem' in result || !zone) return undefined;
  const times = describeSchedule(result.expression);
  return t`${times}, ${zone} time`;
}

type JobFormProps = { readonly job: Job | undefined; readonly commandOn: string | undefined };

function JobForm({ job, commandOn }: JobFormProps) {
  const [draft, setDraft] = useState(() => (job ? draftOf(job) : newDraft(commandOn)));
  const { mutateAsync: createJob } = useCreateJob();
  const { mutateAsync: changeJob } = useChangeJob(job?.id ?? '');
  const isPrompt = draft.kind === 'agent_prompt';
  const isCommand = draft.kind === 'command';
  const isTimed = !isPrompt && !(isCommand && draft.pressed);
  const form = useSheetForm({
    sheetId,
    fields: isTimed ? jobFields : fieldsWithoutTime,
    failed: job ? t`${{ name: job.name }} was not changed` : t`The job was not created`,
  });
  const change = (part: Partial<JobDraft>, ...fields: readonly JobField[]) => {
    setDraft((current) => ({ ...current, ...part }));
    form.forget(...fields);
  };

  const devices = useItemsOf(useDevices(), t`devices`);
  const mayWake = canWakeLater(devices, draft.nodeId) && draft.kind === 'command';
  const titleOfChange = isCommand ? t`Edit command` : t`Edit job`;

  const submit = () => {
    if (isPrompt) {
      form.cancel();
      router.push(startHref());
      return;
    }
    const wakes = mayWake ? draft.wakes : job?.parameters.command?.wake === true;
    const checked = checkDraft({ ...draft, wakes });
    if ('problems' in checked) {
      form.report(checked.problems);
      return;
    }
    const { body } = checked;
    void form.save(async () => {
      if (!job) {
        const created = await createJob({ ...body, kind: draft.kind, enabled: true });
        const { name } = created;
        return {
          title: isCommand ? t`${name} saved` : t`${name} created`,
          message: nextOf(created),
        };
      }
      const changes = changesOf(job, body);
      if (Object.keys(changes).length === 0) return { title: t`Nothing changed` };
      const changed = await changeJob(changes);
      return { title: t`${{ name: changed.name }} saved`, message: nextOf(changed) };
    });
  };

  const runs = summary(draft);

  return (
    <BottomSheet
      id={sheetId}
      inWideWindow="wide"
      fillsPhone
      title={job ? titleOfChange : commandOn === undefined ? t`New job` : t`New command`}
      subtitle={job && !isCommand ? kindLabel(job.kind) : undefined}
    >
      <Reveal open={!isPrompt} inGap="$4">
        <TextField
          label={fieldLabels.name}
          placeholder={isCommand ? t`Restart the web server` : t`My reminder`}
          error={form.problems.name}
          value={draft.name}
          onChangeText={(name) => change({ name }, 'name')}
          maxLength={100}
        />
      </Reveal>
      {job || commandOn !== undefined ? null : (
        <ChoiceGroup
          label={t`What it does`}
          choices={jobKinds}
          selected={draft.kind}
          onSelect={(kind) =>
            change({ kind }, ...jobFields.filter((field) => field.startsWith('parameters.')))
          }
        />
      )}
      <SmoothHeight>
        <Swap at={draft.kind}>
          <YStack gap="$4">
            <KindFields
              draft={draft}
              problems={form.problems}
              computerIsGiven={commandOn !== undefined}
              isNew={job === undefined}
              onChange={change}
            />
          </YStack>
        </Swap>
      </SmoothHeight>
      <Reveal open={isCommand} follows inGap="$4">
        <ChoiceGroup
          label={t`When it runs`}
          choices={starts}
          selected={draft.pressed ? 'pressed' : 'timed'}
          onSelect={(start) => change({ pressed: start === 'pressed' }, 'schedule')}
        />
      </Reveal>
      <WakeFirst
        shown={mayWake}
        hint={t`When it is off or sleeps`}
        wakes={draft.wakes}
        onChange={(wakes) => change({ wakes })}
      />
      <Reveal open={isCommand} follows inGap="$4">
        <WhenAway draft={draft} onChange={change} />
      </Reveal>
      <Reveal open={isTimed} follows inGap="$4">
        <YStack gap="$4">
          <ScheduleFields
            schedule={draft.schedule}
            problems={form.problems}
            onChange={(schedule, fields) => change({ schedule }, ...fields)}
          />
          <TimeZoneField
            value={draft.timeZone}
            error={form.problems.timeZone}
            onChange={(timeZone) => change({ timeZone }, 'timeZone')}
          />
          <Reveal open={runs !== undefined} follows inGap="$4">
            <Text role="status" color="$textMuted">
              {runs}
            </Text>
          </Reveal>
        </YStack>
      </Reveal>
      <FormButtons
        submitLabel={isPrompt ? t`Continue` : job || isCommand ? t`Save` : t`Create job`}
        icon={isPrompt ? 'next' : job ? 'agree' : 'add'}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={submit}
      />
    </BottomSheet>
  );
}

export function JobSheet({ payload }: SheetProps<'job-sheet'>) {
  const job = payload && 'job' in payload ? payload.job : undefined;
  const commandOn = payload && 'commandOn' in payload ? payload.commandOn : undefined;
  return <JobForm job={job} commandOn={commandOn} />;
}
