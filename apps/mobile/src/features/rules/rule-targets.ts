import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';
import type { ReactElement } from 'react';

import { useComputersWithAgents } from '@/features/agents/conversations/computers-with-agents';
import { isComputer } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { chipOf } from '@/features/devices/face-in-chip';
import { phonesOf } from '@/features/devices/presence';
import { whyNobodyWakes } from '@/features/devices/wake-help';
import { useJobs } from '@/features/jobs/jobs-queries';
import { useTags } from '@/features/tags/tags-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { usePageScreens } from '@/features/pages/page-computers';
import { useProblems } from '@/features/problems/problems-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { aboutAgents, chosenApp, type RuleDraft } from './rule-draft';
import { actionWords, triggerWords, type TriggerKind } from './rule-words';

type Choice = { readonly value: string; readonly label: string; readonly icon?: ReactElement };

export const isAboutJob = (kind: TriggerKind) => kind === 'job-done' || kind === 'job-failed';
export const isAboutHome = (kind: TriggerKind) => kind === 'home' || kind === 'away';

const labelOf = (choices: readonly Choice[], id: string) =>
  choices.find(({ value }) => value === id)?.label;

const ringsLoudly = t`At alarm volume, also when silent, for 2 minutes.`;

const shortAddress = (page: string) => page.replace(/^https?:\/\//i, '').replace(/\/$/, '');

export function useRuleTargets(before: RuleDraft) {
  const devicesQuery = useDevices();
  const jobsQuery = useJobs();
  useTellMissing(devicesQuery, t`devices`);
  useTellMissing(jobsQuery, t`jobs`);
  const { data: devices } = devicesQuery;
  const { data: jobs } = jobsQuery;
  const { kinds, query: problems } = useProblems();
  const { data: tags } = useTags();
  const { data: shown } = usePageScreens();
  const withAgents = useComputersWithAgents();
  const { data: nodes } = useNodes();
  const all = devices ?? [];
  const computers = all.filter(isComputer);
  const sleepers = computers.filter(({ hostsHub }) => !hostsHub);
  const wakeable = sleepers.filter(
    ({ id, wakeHelp }) => wakeHelp?.chance !== 'no-card' || before.computers.includes(id),
  );
  const agentWas = before.trigger === 'agent-done' ? before.deviceId : undefined;
  const androids = all.filter(({ os }) => os.toLowerCase() === 'android');
  const ringing = androids.filter(
    ({ id, facts }) => facts?.appVersion !== undefined || before.phones.includes(id),
  );
  return {
    areKnown: devices !== undefined && jobs !== undefined,
    phones: phonesOf(all).map(chipOf),
    devices: all.map(chipOf),
    goOnAndOff: all.filter(({ id, hostsHub }) => !hostsHub || id === before.deviceId).map(chipOf),
    agentsAreKnown: devices !== undefined && nodes !== undefined,
    agentComputers: computers
      .filter(
        ({ id }) =>
          id === agentWas || id === before.agentOn || withAgents.some(({ node }) => node.id === id),
      )
      .map(chipOf),
    computers: wakeable.map(chipOf),
    ringing: ringing.map(chipOf),
    aboutRinging:
      ringing.length < androids.length
        ? [t`Only phones with the tsynapse app.`, ringsLoudly].join(' ')
        : ringsLoudly,
    screens: all
      .filter(
        ({ id }) =>
          before.screens.includes(id) || shown?.items.some(({ deviceId }) => deviceId === id),
      )
      .map(chipOf),
    screensAreKnown: devices !== undefined && shown !== undefined,
    jobs: (jobs ?? []).map(({ id, name }: Job): Choice => ({ value: id, label: name })),
    problems: kinds.map(({ kind, label }): Choice => ({ value: kind, label })),
    problemsAreLoading: problems.isLoading,
    tags: tags?.map(({ id, name }): Choice => ({ value: id, label: name })),
    aboutWaking: (ids: readonly string[]) =>
      wakeable
        .filter(({ id }) => ids.includes(id))
        .flatMap((device) => {
          const reason = whyNobodyWakes(device);
          return reason ? [`${device.displayName}: ${reason}`] : [];
        })
        .join('\n') ||
      (wakeable.length < sleepers.length
        ? t`Only computers with a known network card.`
        : undefined),
  };
}

export type RuleTargets = ReturnType<typeof useRuleTargets>;

function happensIn(draft: RuleDraft, targets: RuleTargets): string | undefined {
  const { trigger: kind, deviceId, problem, endedJob, tag } = draft;
  if (kind === 'message') {
    const words = draft.words.trim();
    const app = chosenApp(draft);
    return words || app ? triggerWords({ kind, words }, app?.name) : undefined;
  }
  const isForAll = kind === 'problem' ? !problem : kind === 'agent-done' && !deviceId;
  if (isForAll) return triggerWords({ kind }, undefined);
  const [choices, id] =
    kind === 'problem'
      ? [targets.problems, problem]
      : isAboutJob(kind)
        ? [targets.jobs, endedJob]
        : kind === 'tag'
          ? [targets.tags ?? [], tag]
          : [targets.devices, deviceId];
  const name = id ? labelOf(choices, id) : undefined;
  return name ? triggerWords({ kind }, name) : undefined;
}

function agentWords(task: string, on: string | undefined, { agentComputers }: RuleTargets): string {
  if (!on) return actionWords('start-agent', `“${task}”`);
  const computer = labelOf(agentComputers, on);
  return actionWords('start-agent', computer && t`on ${computer} “${task}”`);
}

export function wordsOf(draft: RuleDraft, targets: RuleTargets) {
  const { does, computers, jobs, phones, screens, agentOn, text } = draft;
  const page = shortAddress(draft.page.trim());
  const task = draft.task.trim();
  const message = text.trim();
  return {
    happens: happensIn(draft, targets),
    does: [
      ...(does.includes('wake')
        ? computers.map((id) => actionWords('wake', labelOf(targets.computers, id)))
        : []),
      ...(does.includes('run-job')
        ? jobs.map((id) => actionWords('run-job', labelOf(targets.jobs, id)))
        : []),
      ...aboutAgents(does).map((kind) => actionWords(kind, undefined)),
      ...(does.includes('ring')
        ? phones.map((id) => actionWords('ring', labelOf(targets.ringing, id)))
        : []),
      ...(does.includes('send-page') && page
        ? screens.map((id) => {
            const screen = labelOf(targets.screens, id);
            return actionWords('send-page', screen && t`${page} to ${screen}`);
          })
        : []),
      ...(does.includes('start-agent') && task ? [agentWords(task, agentOn, targets)] : []),
      ...(does.includes('message') && message ? [actionWords('message', message)] : []),
    ],
  };
}
