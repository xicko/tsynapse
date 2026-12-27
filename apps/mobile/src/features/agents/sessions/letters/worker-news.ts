import { t } from '@lingui/core/macro';

import { withoutMarks } from '../../text/marked-text';

type News = {
  readonly state: string;
  readonly failed: boolean;
  readonly note: string;
  readonly said?: string;
};

export type Worker = {
  readonly handle: string;
  readonly name: string;
  readonly computer: string;
  readonly news: readonly News[];
};

type OpenWorker = Omit<Worker, 'news'> & { readonly news: News[] };

const states: Readonly<Record<string, string>> = {
  'writes to you:': t`Wrote`,
  'failed:': t`Failed`,
  'was stopped by the owner.': t`You stopped it`,
  'reached its usage limit and': t`Reached its usage limit`,
  'stopped its turn, because the owner did not answer its request.': t`Stopped its turn, because you did not answer`,
  'ended its turn.': t`Ended its turn`,
};
const who = String.raw`(?<name>.+?) \((?<handle>[0-9a-f]{6})\) on (?<computer>.+?)`;
const what = Object.keys(states)
  .map((state) => state.replace('.', String.raw`\.`))
  .join('|');
const lineOfNews = new RegExp(`^${who} (?<state>${what})(?: (?<note>.*))?$`);
const stoppedTurn = new RegExp(String.raw`^The owner stopped the turn of ${who}\. It rests\.$`);
const beforeText = /(?:^| )Its last message:$/;

function asSentence(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function readLine(line: string) {
  const found = lineOfNews.exec(line)?.groups ?? stoppedTurn.exec(line)?.groups;
  if (!found) return undefined;
  const { name = '', handle = '', computer = '', state = '', note = '' } = found;
  return {
    worker: { name, handle, computer },
    news: {
      state: states[state] ?? t`You stopped its turn`,
      failed: state === 'failed:',
      note: asSentence(note.replace(beforeText, '')),
    },
  };
}

export function workersIn(text: string): readonly Worker[] | undefined {
  const workers = new Map<string, OpenWorker>();
  let current: OpenWorker | undefined;
  for (const part of text.split('\n\n').slice(1)) {
    const last = current?.news.at(-1);
    const said = withoutMarks(part);
    if (said !== undefined) {
      if (!last || last.said !== undefined) return undefined;
      current?.news.splice(-1, 1, { ...last, said });
      continue;
    }
    const read = readLine(part);
    if (!read) return undefined;
    const { handle } = read.worker;
    current = workers.get(handle) ?? { ...read.worker, news: [] };
    current.news.push(read.news);
    workers.set(handle, current);
  }
  return workers.size > 0 ? [...workers.values()] : undefined;
}
