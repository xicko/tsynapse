import type { AgentEvent } from '@tsynapse/api';

import { withoutMarks } from '../../text/marked-text';

type Told = NonNullable<AgentEvent['news']>[number];

const kinds: Readonly<Record<string, Told['kind']>> = {
  'writes to you:': 'message',
  'failed:': 'failed',
  'was stopped by the owner.': 'stopped',
  'reached its usage limit and': 'limit',
  'stopped its turn, because the owner did not answer its request.': 'unanswered',
  'ended its turn.': 'ended',
};
const who = String.raw`(?<worker>.+?) \((?<handle>[0-9a-f]{6})\) on (?<computer>.+?)`;
const what = Object.keys(kinds)
  .map((words) => words.replace('.', String.raw`\.`))
  .join('|');
const lineOfNews = new RegExp(`^${who} (?<words>${what})(?: (?<note>.*))?$`);
const stoppedTurn = new RegExp(String.raw`^The owner stopped the turn of ${who}\. It rests\.$`);
const beforeText = /(?:^| )Its last message:$/;

function readLine(line: string): Told | undefined {
  const found = lineOfNews.exec(line)?.groups ?? stoppedTurn.exec(line)?.groups;
  if (!found) return undefined;
  const { worker = '', handle = '', computer = '', words = '', note = '' } = found;
  const reason = note.replace(beforeText, '');
  return {
    kind: kinds[words] ?? 'paused',
    worker,
    handle,
    computer,
    ...(reason ? { reason } : {}),
  };
}

export function newsFromText(text: string): readonly Told[] {
  const news: Told[] = [];
  for (const part of text.split('\n\n').slice(1)) {
    const said = withoutMarks(part);
    const last = news.at(-1);
    if (said === undefined) {
      const read = readLine(part);
      if (!read) return [];
      news.push(read);
    } else {
      if (!last || last.said !== undefined) return [];
      news.splice(-1, 1, { ...last, said });
    }
  }
  return news;
}
