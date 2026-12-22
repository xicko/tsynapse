import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';

const types = 'feat|fix|refactor|perf|docs|test|chore|build|ci|style|revert';
const format = new RegExp(`^(${types})\\([a-z0-9._/-]+\\)!?: \\S.*$`);
const exempt =
  /^(Merge (branch|branches|remote-tracking|tag|commit|pull request) |Revert "|(fixup|squash|amend)! )/;
const attribution = /^(co-authored-by:|.*generated with \[?claude)/im;
const maxLength = 100;

function problems(message) {
  const lines = message.split('\n').filter((line) => !line.startsWith('#'));
  const subject = lines.find((line) => line.trim() !== '') ?? '';
  const found = [];
  if (exempt.test(subject)) return found;
  if (!format.test(subject))
    found.push(`expected "type(scope): concise message", got "${subject}"`);
  const text = subject.replace(/^[^:]*: /, '');
  if ([...text].length > maxLength) found.push(`subject text is over ${maxLength} characters`);
  if (attribution.test(lines.join('\n'))) found.push('remove the attribution line');
  return found;
}

function messages(args) {
  if (args[0] === '--file') return [readFileSync(args[1], 'utf8')];
  if (args[0] === '--title') return [args[1]];
  const log = execFileSync('git', ['log', '--no-merges', '--format=%B%x00', args[1]], {
    encoding: 'utf8',
  });
  return log
    .split('\0')
    .map((entry) => entry.trim())
    .filter(Boolean);
}

const failures = messages(process.argv.slice(2)).flatMap(problems);
for (const failure of failures) console.error(failure);
process.exit(failures.length === 0 ? 0 : 1);
