import type { AgentEvent } from '@tsynapse/api';

export type StepAction = NonNullable<AgentEvent['action']>;

const actionsOfTools: Readonly<Record<string, StepAction>> = {
  Agent: 'task',
  Bash: 'run',
  Edit: 'edit',
  Glob: 'search',
  Grep: 'search',
  MultiEdit: 'edit',
  NotebookEdit: 'edit',
  PowerShell: 'run',
  Read: 'read',
  Task: 'task',
  WebFetch: 'fetch',
  WebSearch: 'search',
  Write: 'edit',
  command: 'run',
  'file change': 'edit',
  'web search': 'search',
};

const webSearches = ['WebSearch', 'web search'];
const describedLine = /^[\w ]{1,40}: (.+)$/;

export function actionOf({ action, tool = '' }: Pick<AgentEvent, 'action' | 'tool'>): StepAction {
  if (action) return action;
  return (Object.hasOwn(actionsOfTools, tool) ? actionsOfTools[tool] : undefined) ?? 'other';
}

export function searchesTheWeb({ tool = '' }: AgentEvent): boolean {
  return webSearches.includes(tool);
}

export function aboutOf({ kind, action, about, detail = '' }: AgentEvent): string {
  if (about) return about;
  if (action || kind !== 'tool') return '';
  const end = detail.indexOf('\n');
  const line = end === -1 ? detail : detail.slice(0, end);
  return describedLine.exec(line)?.[1] ?? line;
}
