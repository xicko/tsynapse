import type { Device, Job } from '@tsynapse/api';

import { isComputer } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { phonesOf } from '@/features/devices/presence';
import { whyNobodyWakes } from '@/features/devices/wake-help';
import { useJobs } from '@/features/jobs/jobs-queries';

import { chosenApp, type RuleDraft } from './rule-draft';
import { actionWords, triggerWords, type TriggerKind } from './rule-words';

type Choice = { readonly value: string; readonly label: string };

export const isAboutHome = (kind: TriggerKind) => kind === 'home' || kind === 'away';

const named = ({ id, displayName }: Device): Choice => ({ value: id, label: displayName });
const labelOf = (choices: readonly Choice[], id: string) =>
  choices.find(({ value }) => value === id)?.label;

export function useRuleTargets() {
  const { data: devices } = useDevices();
  const { data: jobs } = useJobs();
  const all = devices ?? [];
  const wakeable = all.filter((device) => isComputer(device) && !device.hostsHub);
  return {
    areKnown: devices !== undefined && jobs !== undefined,
    phones: phonesOf(all).map(named),
    devices: all.map(named),
    computers: wakeable.map(named),
    ringing: all.filter(({ os }) => os.toLowerCase() === 'android').map(named),
    jobs: (jobs ?? []).map(({ id, name }: Job): Choice => ({ value: id, label: name })),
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

function happensIn(draft: RuleDraft, { devices }: RuleTargets): string | undefined {
  const { trigger: kind, deviceId } = draft;
  if (kind === 'message') {
    const words = draft.words.trim();
    const app = chosenApp(draft);
    return words || app ? triggerWords({ kind, words }, app?.name) : undefined;
  }
  const device = deviceId ? labelOf(devices, deviceId) : undefined;
  return device ? triggerWords({ kind }, device) : undefined;
}

export function wordsOf(draft: RuleDraft, targets: RuleTargets) {
  const { does, computers, jobs, phones, text } = draft;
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
      ...(does.includes('ring')
        ? phones.map((id) => actionWords('ring', labelOf(targets.ringing, id)))
        : []),
      ...(does.includes('message') && message ? [actionWords('message', message)] : []),
    ],
  };
}
