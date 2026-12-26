import { execFileSync } from 'node:child_process';

const largest = 256 * 1024 * 1024;
const fromOthers =
  /(^|\/)(pnpm-lock\.yaml|[^/]+\.(lock|sum|patch)|LICENSE[^/]*|THIRD_PARTY\.md)$|^scripts\/licenses\//;

export function git(folder, ...given) {
  return execFileSync('git', ['-c', 'core.quotePath=false', ...given], {
    cwd: folder,
    encoding: 'utf8',
    maxBuffer: largest,
  });
}

export function addedLines(folder, ...what) {
  const given = ['--unified=0', '--no-color', '--no-ext-diff', '--diff-filter=d', ...what];
  const added = [];
  let path;
  let line = 0;
  let left = 0;
  for (const text of git(folder, 'diff', ...given).split('\n')) {
    if (left > 0 && text.startsWith('+')) {
      if (path) added.push({ place: `${path}:${line}`, text: text.slice(1) });
      line += 1;
      left -= 1;
    } else if (left === 0 && /^\+\+\+ "?b\//.test(text)) {
      const name = text.replace(/^\+\+\+ "?b\//, '').replace(/["\t]+$/, '');
      path = fromOthers.test(name) ? undefined : name;
      if (path) added.push({ place: path, text: name });
    } else {
      const hunk = /^@@ -\S+ \+(\d+)(?:,(\d+))? @@/.exec(text);
      if (hunk) [line, left] = [Number(hunk[1]), Number(hunk[2] ?? 1)];
    }
  }
  return added;
}

export function linesOf(place, text) {
  return text.split('\n').map((line, index) => ({ place: `${place}:${index + 1}`, text: line }));
}

export function messagesIn(folder, range) {
  const log = git(folder, 'log', '--no-merges', '--format=%h%n%B%x00', range);
  return log
    .split('\0')
    .map((entry) => entry.trim())
    .filter(Boolean)
    .flatMap((entry) => {
      const [commit, ...lines] = entry.split('\n');
      return hadThisRule(folder, commit) ? linesOf(`commit ${commit}`, lines.join('\n')) : [];
    });
}

function hadThisRule(folder, commit) {
  return git(folder, 'ls-tree', '--name-only', commit, 'scripts/private') !== '';
}
