import type { Device, Job } from '@tsynapse/api';

import { isComputer } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { phonesOf } from '@/features/devices/presence';
import { whyNobodyWakes } from '@/features/devices/wake-help';
import { useJobs } from '@/features/jobs/jobs-queries';
import { useTags } from '@/features/tags/tags-queries';
import { usePageScreens } from '@/features/pages/page-computers';
import { useProblems } from '@/features/problems/problems-queries';

import { aboutAgents, chosenApp, type RuleDraft } from './rule-draft';
import { actionWords, triggerWords, type TriggerKind } from './rule-words';

type Choice = { readonly value: string; readonly label: string };

export const isAboutJob = (kind: TriggerKind) => kind === 'job-done' || kind === 'job-failed';
export const isAboutHome = (kind: TriggerKind) => kind === 'home' || kind === 'away';

const named = ({ id, displayName }: Device): Choice => ({ value: id, label: displayName });
const labelOf = (choices: readonly Choice[], id: string) =>
  choices.find(({ value }) => value === id)?.label;

const shortAddress = (page: string) => page.replace(/^https?:\/\//i, '').replace(/\/$/, '');

export function useRuleTargets() {
  const { data: devices } = useDevices();
  const { data: jobs } = useJobs();
  const { kinds } = useProblems();
  const { data: tags } = useTags();
  const { data: shown } = usePageScreens();
  const all = devices ?? [];
  const wakeable = all.filter((device) => isComputer(device) && !device.hostsHub);
  return {
    areKnown: devices !== undefined && jobs !== undefined,
    phones: phonesOf(all).map(named),
    devices: all.map(named),
    everyComputer: all.filter(isComputer).map(named),
    computers: wakeable.map(named),
    ringing: all.filter(({ os }) => os.toLowerCase() === 'android').map(named),
    screens: all.filter(({ id }) => shown?.items.some((one) => one.deviceId === id)).map(named),
    screensAreKnown: devices !== undefined && shown !== undefined,
    jobs: (jobs ?? []).map(({ id, name }: Job): Choice => ({ value: id, label: name })),
    problems: kinds.map(({ kind, label }): Choice => ({ value: kind, label })),
    tags: tags?.map(({ id, name }): Choice => ({ value: id, label: name })),
    whyNot: (ids: readonly string[]) =>
      wakeable
        .filter(({ id }) => ids.includes(id))
        .flatMap((device) => {
          const reason = whyNobodyWakes(device);
          return reason ? [`${device.displayName}: ${reason}`] : [];
        })
        .join('\n'),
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

function agentWords(task: string, on: string | undefined, { everyComputer }: RuleTargets): string {
  if (!on) return actionWords('start-agent', `“${task}”`);
  const computer = labelOf(everyComputer, on);
  return actionWords('start-agent', computer && `on ${computer} “${task}”`);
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
            return actionWords('send-page', screen && `${page} to ${screen}`);
          })
        : []),
      ...(does.includes('start-agent') && task ? [agentWords(task, agentOn, targets)] : []),
      ...(does.includes('message') && message ? [actionWords('message', message)] : []),
    ],
  };
}
