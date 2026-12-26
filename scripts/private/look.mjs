import { addedLines, linesOf, messagesIn } from './changes.mjs';
import { listIsMissing, openFinder, readList } from './find.mjs';

const advice =
  'Everything here is written as if a stranger read it. What belongs to one person or one ' +
  'computer goes into a file with a name like notes.local.md, which Git ignores.';

function lookThrough(folder, lines) {
  const list = readList();
  const find = openFinder({ folder, list });
  const problems = lines.flatMap(({ place, text }) =>
    find(text).map((problem) => `${place}: ${problem}`),
  );
  if (problems.length > 0) problems.push(advice);
  return { problems, note: list ? undefined : listIsMissing };
}

export function lookAtText(folder, place, text) {
  return lookThrough(folder, linesOf(place, text));
}

export function lookAtStaged(folder) {
  return lookThrough(folder, addedLines(folder, '--cached'));
}

export function lookAtRange(folder, range) {
  const added = addedLines(folder, range.replace('..', '...'));
  return lookThrough(folder, [...messagesIn(folder, range), ...added]);
}
