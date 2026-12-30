import { t } from '@lingui/core/macro';
import type { AgentPrompt, Job } from '@tsynapse/api';

import { BottomSheet, Problem, Reveal, scale, Text } from '@tsynapse/ui';
import type { SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { useNoAutoAtNight } from '../agents/auto-at-night';
import { MultilineField } from '../agents/multiline-field';
import { sessionName } from '../agents/session-name';
import { useSession } from '../agents/sessions/session-queries';
import { useComputers } from '../agents/use-computers';
import { useProviderAt } from '../agents/use-providers';
import { useDevices } from '../devices/devices-queries';
import { useChangeJob, useCreateJob } from '../jobs/jobs-queries';
import { newSessionText } from '../jobs/prompt-text';

import { canWakeLater } from './can-wake-later';
import {
  changesIn,
  checkLater,
  laterFields,
  laterOf,
  newLater,
  promptWith,
  type LaterDraft,
  type LaterField,
  type LaterPlan,
} from './later-draft';
import { momentWords, resetOf, whenWords } from './moments';
import { laterSheetId, type LaterRequest } from './open-later';
import { WakeFirst } from './wake-first';
import { WhenFields } from './when-fields';
import { WhenOffChoice } from './when-off-choice';

const promptLimit = 100_000;

function agentOf(request: LaterRequest): AgentPrompt {
  switch (request.kind) {
    case 'session':
      return { text: request.text, sessionId: request.session.id };
    case 'start':
      return request.agent;
    case 'job':
      return request.job.parameters.agent ?? { text: '' };
  }
}

function useReset({ sessionId, nodeId, provider }: AgentPrompt, now: number) {
  const { data: session } = useSession(sessionId ?? '', sessionId !== undefined);
  const where = session ?? (nodeId && provider ? { nodeId, provider } : undefined);
  return resetOf(useProviderAt(where), now, session);
}

function useMayWake({ sessionId, nodeId }: AgentPrompt): boolean {
  const { data: session } = useSession(sessionId ?? '', sessionId !== undefined);
  const devices = useItemsOf(useDevices(), t`devices`);
  return canWakeLater(devices, sessionId ? session?.nodeId : nodeId);
}

function Target({ agent }: { readonly agent: AgentPrompt }) {
  const { sessionId } = agent;
  const { data: session } = useSession(sessionId ?? '', sessionId !== undefined);
  const computers = useComputers();
  const withoutAuto = useNoAutoAtNight(agent, session);
  const words = sessionId
    ? (session && sessionName(session)) || t`A session that is there already`
    : newSessionText(agent, computers.nameOf);
  return (
    <YStack>
      <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
        {words}
      </Text>
      <Reveal open={withoutAuto !== undefined}>
        <Problem pt="$1" tone="warning">
          {withoutAuto}
        </Problem>
      </Reveal>
    </YStack>
  );
}

const olderHub = t`The hub needs an update to wake the computer.`;

function wakeMissing(job: Job, { wake }: LaterPlan): string | undefined {
  return wake && !job.parameters.agent?.wake ? olderHub : undefined;
}

function planned(job: Job, now: number): string {
  if (job.runAt) return t`Is sent ${{ moment: momentWords(job.runAt, now).toLowerCase() }}`;
  const when = whenWords(job, now);
  if (!job.nextRunAt) return when;
  return t`${when}, first ${{ moment: momentWords(job.nextRunAt, now).toLowerCase() }}`;
}

function LaterForm({ request }: { readonly request: LaterRequest }) {
  const job = request.kind === 'job' ? request.job : undefined;
  const agent = agentOf(request);
  const now = useNow();
  const reset = useReset(agent, now);
  const mayWake = useMayWake(agent);
  const [draft, setDraft] = useState<LaterDraft>(() =>
    job ? laterOf(job, Date.now()) : newLater(agent.text, Date.now()),
  );
  const { mutateAsync: create } = useCreateJob();
  const { mutateAsync: change } = useChangeJob(job?.id ?? '');
  const form = useSheetForm({
    sheetId: laterSheetId,
    fields: laterFields,
    failed: job ? t`The prompt was not changed` : t`Nothing is planned`,
  });

  const update = (part: Partial<LaterDraft>, ...fields: readonly LaterField[]) => {
    setDraft((current) => ({ ...current, ...part }));
    form.forget(...fields);
  };

  const save = async () => {
    const wakes = mayWake ? draft.wakes : agent.wake === true;
    const checked = checkLater({ ...draft, wakes }, Date.now(), reset);
    if ('problems' in checked) {
      form.report(checked.problems);
      return;
    }
    const { plan } = checked;
    const outcome = (saved: Job) =>
      [planned(saved, Date.now()), wakeMissing(saved, plan)].filter(Boolean).join('. ');
    await form.save(async () => {
      if (job) {
        const changes = changesIn(job, plan);
        if (Object.keys(changes).length === 0) return { title: t`Nothing changed` };
        const changed = await change(changes);
        return { title: t`Saved`, message: outcome(changed) };
      }
      const { timeZone, times } = plan;
      const parameters = { agent: promptWith(agent, plan) };
      const made = await create({
        kind: 'agent_prompt',
        enabled: true,
        timeZone,
        parameters,
        ...times,
      });
      if (request.kind !== 'job') request.onPlanned?.(agent.text);
      return { title: t`Planned`, message: outcome(made) };
    });
  };

  return (
    <>
      <Target agent={agent} />
      <MultilineField
        label={t`What should it do?`}
        value={draft.text}
        onChangeText={(text) => update({ text }, 'text')}
        onSubmit={() => void save()}
        error={form.problems.text}
        maxLength={promptLimit}
        minH={scale.size[11]}
        mostLines={8}
      />
      <WhenFields
        draft={draft}
        now={now}
        reset={reset}
        problems={form.problems}
        onChange={update}
      />
      <WhenOffChoice whenOff={draft.whenOff} onChange={(whenOff) => update({ whenOff })} />
      <WakeFirst shown={mayWake} wakes={draft.wakes} onChange={(wakes) => update({ wakes })} />
      <Reveal open={draft.moment === 'repeat'} follows inGap="$4">
        <Text
          fontSize="$2"
          color="$textMuted"
        >{t`After 3 failed runs in a row it stops and tells you.`}</Text>
      </Reveal>
      <FormButtons
        submitLabel={job ? t`Save` : t`Plan it`}
        icon={job ? 'agree' : 'schedule'}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={() => void save()}
      />
    </>
  );
}

const titles = {
  session: t`Send later`,
  start: t`Start later`,
  job: t`Change a planned prompt`,
} as const;

export function LaterSheet({ payload }: SheetProps<'later-sheet'>) {
  return (
    <BottomSheet
      id={laterSheetId}
      inWideWindow="wide"
      fillsPhone
      title={payload ? titles[payload.kind] : titles.session}
    >
      {payload ? <LaterForm request={payload} /> : null}
    </BottomSheet>
  );
}
