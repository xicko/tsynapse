import { plural } from '@lingui/core/macro';
import type { AgentHelper, AgentHelperStep } from '@tsynapse/api';

import type { RingState } from '@tsynapse/ui';

import { titleOf, type StepTitle } from '../sessions/steps/words';

export function helpersWork(count: number): string {
  return plural(count, { one: '# helper works', other: '# helpers work' });
}

export function stepsText(count: number): string {
  return plural(count, { one: '# step', other: '# steps' });
}

type Named = { readonly description?: string; readonly kind?: string };

export function kindOfHelper({ kind }: Named): string {
  return kind || 'Helper';
}

export function helperName(helper: Named): string {
  return [kindOfHelper(helper), helper.description].filter(Boolean).join(': ');
}

export function nameOfAsker({ kind, description }: Named): string {
  return [kind, description].filter(Boolean).join(': ') || 'Without a name';
}

export function askingHelper({ kind, description }: Named): string {
  const name = description || kind;
  return name ? `Helper: ${name}` : 'A helper';
}

const endings = { finished: 'Finished', failed: 'Failed', stopped: 'Stopped' } as const;

export function signOf({ state }: AgentHelper): RingState {
  return state === 'finished' ? 'done' : state;
}

export function endingOf({ state, reason }: AgentHelper): string | undefined {
  if (state === 'working') return undefined;
  return [endings[state], reason].filter(Boolean).join(': ');
}

export function titleOfNewest(step: AgentHelperStep): StepTitle {
  const started = { ...step, kind: 'tool', sequence: 0, at: '' } as const;
  return titleOf({ started, ended: undefined, notes: [], isOver: false });
}
