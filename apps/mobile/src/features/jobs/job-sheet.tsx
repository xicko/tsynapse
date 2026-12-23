import type { Job } from '@tsynapse/api';
import { Check, Plus } from '@tamagui/lucide-icons';
import { BottomSheet, ChoiceGroup, Reveal, SmoothHeight, Swap, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { timeHereAndIn } from '@/time/format-time';

import {
  changesOf,
  checkDraft,
  draftOf,
  fieldLabels,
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

const sheetId = 'job-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'job-sheet': SheetDefinition<{ payload: { readonly job: Job } | undefined }>;
  }
}

function nextRunOf({ nextRunAt, timeZone }: Job): string | undefined {
  return nextRunAt ? `Next run: ${timeHereAndIn(nextRunAt, timeZone, Date.now())}` : undefined;
}

function summary({ schedule, timeZone }: JobDraft): string | undefined {
  const result = toExpression(schedule);
  if ('problem' in result || !timeZone.trim()) return undefined;
  return `${describeSchedule(result.expression)}, ${timeZone.trim()} time`;
}

function JobForm({ job }: { readonly job: Job | undefined }) {
  const [draft, setDraft] = useState(() => (job ? draftOf(job) : newDraft()));
  const { mutateAsync: createJob } = useCreateJob();
  const { mutateAsync: changeJob } = useChangeJob(job?.id ?? '');
  const form = useSheetForm({
    sheetId,
    fields: jobFields,
    failed: job ? `${job.name} was not changed` : 'The job was not created',
  });
  const change = (part: Partial<JobDraft>, ...fields: readonly JobField[]) => {
    setDraft((current) => ({ ...current, ...part }));
    form.forget(...fields);
  };

  const submit = () => {
    const checked = checkDraft(draft);
    if ('problems' in checked) {
      form.report(checked.problems);
      return;
    }
    const { body } = checked;
    void form.save(async () => {
      if (!job) {
        const created = await createJob({ ...body, kind: draft.kind, enabled: true });
        return { title: `${created.name} created`, message: nextRunOf(created) };
      }
      const changes = changesOf(job, body);
      if (Object.keys(changes).length === 0) return { title: 'Nothing changed' };
      const changed = await changeJob(changes);
      return { title: `${changed.name} saved`, message: nextRunOf(changed) };
    });
  };

  const marked = jobFields
    .filter((field) => form.problems[field])
    .map((field) => fieldLabels[field]);
  const runs = summary(draft);

  return (
    <BottomSheet
      id={sheetId}
      inWideWindow="wide"
      title={job ? 'Edit job' : 'New job'}
      subtitle={job ? kindLabel(job.kind) : undefined}
    >
      <SheetScroll>
        <TextField
          label={fieldLabels.name}
          placeholder="My reminder"
          error={form.problems.name}
          value={draft.name}
          onChangeText={(name) => change({ name }, 'name')}
          maxLength={100}
        />
        {job ? null : (
          <ChoiceGroup
            label="What it does"
            choices={jobKinds}
            selected={draft.kind}
            onSelect={(kind) =>
              change({ kind }, 'parameters.message', 'parameters.since', 'parameters.url')
            }
          />
        )}
        <SmoothHeight>
          <Swap at={draft.kind}>
            <YStack gap="$4">
              <KindFields draft={draft} problems={form.problems} onChange={change} />
            </YStack>
          </Swap>
        </SmoothHeight>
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
      </SheetScroll>
      <FormButtons
        submitLabel={job ? 'Save' : 'Create job'}
        busyLabel={job ? 'Saving…' : 'Creating…'}
        icon={job ? Check : Plus}
        busy={form.busy}
        problem={
          form.formProblem ??
          (marked.length > 0 ? `Please check: ${marked.join(', ')}.` : undefined)
        }
        onCancel={form.cancel}
        onSubmit={submit}
      />
    </BottomSheet>
  );
}

export function JobSheet({ payload }: SheetProps<'job-sheet'>) {
  return <JobForm job={payload?.job} />;
}
