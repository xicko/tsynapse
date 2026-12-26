import type { AgentPrompt, Job } from '@tsynapse/api';
import { CalendarClock, Check } from '@tamagui/lucide-icons';
import { BottomSheet, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useNow } from '@/time/use-now';

import { useNoAutoAtNight } from '../agents/auto-at-night';
import { MultilineField } from '../agents/multiline-field';
import { useSession } from '../agents/sessions/session-queries';
import { revealHidden } from '../agents/text/plain-text';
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
  const { data: devices = [] } = useDevices();
  return canWakeLater(devices, sessionId ? session?.nodeId : nodeId);
}

function Target({ agent }: { readonly agent: AgentPrompt }) {
  const { sessionId } = agent;
  const { data: session } = useSession(sessionId ?? '', sessionId !== undefined);
  const computers = useComputers();
  const withoutAuto = useNoAutoAtNight(agent, session);
  const words = sessionId
    ? revealHidden(session?.title ?? 'A session that is there already')
    : newSessionText(agent, computers.nameOf);
  return (
    <YStack>
      <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
        {words}
      </Text>
      <Reveal open={withoutAuto !== undefined}>
        <Text role="alert" pt="$1" fontSize="$2" color="$warningText">
          {withoutAuto}
        </Text>
      </Reveal>
    </YStack>
  );
}

const olderHub = 'The hub is older than this app, so it does not wake the computer.';

function wakeMissing(job: Job, { wake }: LaterPlan): string | undefined {
  return wake && !job.parameters.agent?.wake ? olderHub : undefined;
}

function planned(job: Job, now: number): string {
  if (job.runAt) return `Goes out ${momentWords(job.runAt, now).toLowerCase()}`;
  const next = job.nextRunAt ? `, first ${momentWords(job.nextRunAt, now).toLowerCase()}` : '';
  return `${whenWords(job, now)}${next}`;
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
    failed: job ? 'The prompt was not changed' : 'Nothing is planned',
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
        if (Object.keys(changes).length === 0) return { title: 'Nothing changed' };
        const changed = await change(changes);
        return { title: 'Saved', message: outcome(changed) };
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
      return { title: 'Planned', message: outcome(made) };
    });
  };

  return (
    <>
      <SheetScroll>
        <Target agent={agent} />
        <MultilineField
          label="What should it do?"
          value={draft.text}
          onChangeText={(text) => update({ text }, 'text')}
          onSubmit={() => void save()}
          error={form.problems.text}
          maxLength={promptLimit}
          minH={88}
          tallest={200}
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
          <Text fontSize="$2" color="$textMuted">
            It stops by itself when 3 runs in a row fail, and tells you once.
          </Text>
        </Reveal>
      </SheetScroll>
      <FormButtons
        submitLabel={job ? 'Save' : 'Plan it'}
        busyLabel={job ? 'Saving…' : 'Planning…'}
        icon={job ? Check : CalendarClock}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={() => void save()}
      />
    </>
  );
}

const titles = {
  session: 'Send later',
  start: 'Start later',
  job: 'Change a planned prompt',
} as const;

export function LaterSheet({ payload }: SheetProps<'later-sheet'>) {
  return (
    <BottomSheet
      id={laterSheetId}
      inWideWindow="wide"
      title={payload ? titles[payload.kind] : titles.session}
    >
      {payload ? <LaterForm request={payload} /> : null}
    </BottomSheet>
  );
}
