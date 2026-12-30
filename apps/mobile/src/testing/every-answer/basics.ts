export const now = '2026-01-02T15:00:00Z';

export const at = (minutes: number) =>
  new Date(Date.parse(now) + minutes * 60_000).toISOString().replace('.000Z', 'Z');

export const idOf = (number: number) =>
  `01940000-0000-7000-8000-${String(number).padStart(12, '0')}`;

export const listOf = <Item>(count: number, create: (index: number) => Item) =>
  Array.from({ length: count }, (_, index) => create(index));

export const words = 'Some words that need more than one line on a phone. ';
export const checksum = 'a'.repeat(64);

export const ids = {
  session: idOf(1),
  project: idOf(2),
  worker: idOf(3),
  helper: idOf(4),
  approval: idOf(5),
  agentPage: idOf(6),
  file: idOf(7),
  job: idOf(8),
  folder: idOf(9),
  group: idOf(10),
  terminal: idOf(11),
  conversation: idOf(12),
  workerAsk: idOf(724),
};
