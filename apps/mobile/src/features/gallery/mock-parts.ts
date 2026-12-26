import type { AgentChange, AgentEvent, AgentSession, Battery, Device } from '@tsynapse/api';

import type { MockData } from './mock-data';

const begun = Date.now();
const minute = 60_000;

export const mockNow = begun;
export const ago = (minutes: number): string => new Date(begun - minutes * minute).toISOString();

const code =
  'const isChanged = saved === typed;\nconst total = items.reduce((sum, { size }) => sum + size, 0);';

export function markdownFrom({ line, text, items }: MockData): string {
  const [first] = items;
  return [
    `## ${line}`,
    text,
    items
      .slice(0, 8)
      .map(({ title, detail = '' }) => `- **${title}** ${detail}`)
      .join('\n'),
    `Run \`pnpm build\`, or read [the guide](https://example.com/guide).`,
    `\`\`\`ts\n${code}\n\`\`\``,
    `| Name | What |\n| --- | --- |\n${items
      .slice(0, 6)
      .map(({ title, detail = '' }) => `| ${title} | ${detail.replaceAll('\n', ' ')} |`)
      .join('\n')}`,
    `> ${first?.title ?? ''}`,
  ].join('\n\n');
}

function quoted(text: string): string {
  return text
    .split('\n')
    .map((line) => `> ${line}`)
    .join('\n');
}

export function newsFrom(data: MockData): string {
  const [computer = ''] = data.labels;
  const parts = data.items.slice(0, 12).map(({ title }, index) => {
    const name = `${title} (${index.toString(16).padStart(6, '0')}) on ${computer}`;
    if (index % 3 === 1) return `${name} failed: ${data.problem}`;
    const does = index % 3 === 0 ? 'ended its turn. Its last message:' : 'writes to you:';
    return `${name} ${does}\n\n${quoted(index === 0 ? markdownFrom(data) : data.text)}`;
  });
  return ['News of the workers.', ...parts].join('\n\n');
}

export function letterFrom(data: MockData): string {
  const opening = 'The manager of this project, another agent, gives you this task:';
  return `${opening}\n\n${quoted(markdownFrom(data))}`;
}

export function changeFrom({ line, address, count }: MockData): AgentChange {
  return {
    path: `src/${address}/settings-page.tsx`,
    kind: 'change',
    added: count,
    removed: 2,
    diff: `@@ -1,3 +1,3 @@\n import { Text } from 'tamagui';\n-const title = 'Settings';\n+const title = '${line}';\n export default title;\n`,
  };
}

export function eventWith(text: string, more: Partial<AgentEvent> = {}): AgentEvent {
  return { sequence: 1, at: ago(3), kind: 'message', text, ...more };
}

export function sessionWith(
  title: string,
  state: AgentSession['state'],
  more: Partial<AgentSession> = {},
): AgentSession {
  return {
    id: `gallery-${state}`,
    nodeId: 'desk',
    provider: 'claude',
    directory: '/projects/shop',
    title,
    prompt: title,
    state,
    approvalPolicy: 'ask',
    createdAt: ago(90),
    createdBy: 'phone',
    updatedAt: ago(4),
    lastSequence: 12,
    ...more,
  };
}

export function batteryWith(level: number, more: Partial<Battery> = {}): Battery {
  return { level, charging: false, measuredAt: ago(6), ...more };
}

export function deviceWith(displayName: string, os: string, online = true): Device {
  return {
    id: `gallery-${os}`,
    name: 'desk.example.test',
    displayName,
    hostname: displayName,
    os,
    addresses: ['192.0.2.10'],
    tags: [],
    online,
    current: false,
    config: { alertsEnabled: true, batterySyncEnabled: true },
  };
}
