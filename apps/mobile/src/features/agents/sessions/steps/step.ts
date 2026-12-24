import type { AgentChange, AgentEvent } from '@tsynapse/api';

import { aboutOf, actionOf, type StepAction } from './step-actions';

export type Step = {
  readonly started: AgentEvent | undefined;
  readonly ended: AgentEvent | undefined;
  readonly notes: readonly AgentEvent[];
  readonly isOver: boolean;
};

export type Entry = Step | { readonly note: AgentEvent };

export type StepStatus = 'running' | 'waiting' | 'done' | 'failed' | 'unknown';

const noChanges: readonly AgentChange[] = [];

export function isStep(entry: Entry): entry is Step {
  return !('note' in entry);
}

export function firstEventOf(entry: Entry): AgentEvent | undefined {
  return isStep(entry) ? (entry.started ?? entry.ended) : entry.note;
}

export function statusOf({ started, ended, notes, isOver }: Step): StepStatus {
  if (ended) return ended.detail === 'failed' ? 'failed' : 'done';
  if (isOver || !started) return 'unknown';
  return notes.at(-1)?.text === 'waiting' ? 'waiting' : 'running';
}

export function changesOf({ ended }: Step): readonly AgentChange[] {
  return ended?.changes ?? noChanges;
}

export function describe({ started, ended }: Step) {
  const event = ended?.action ? ended : (started ?? ended);
  if (!event) return { event: undefined, action: 'other' as StepAction, about: '', tool: '' };
  const about = aboutOf(event) || (started ? aboutOf(started) : '');
  return { event, action: actionOf(event), about, tool: event.tool ?? started?.tool ?? '' };
}
