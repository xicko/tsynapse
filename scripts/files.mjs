import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';

const generatedHeader = /^\/\/ Code generated .* DO NOT EDIT\.$/m;
const generatedPaths = [/^packages\/api\/src\/schema\.ts$/, /\.gen\.ts$/, /\/gradlew(\.bat)?$/];

export function trackedFiles({ staged = false } = {}) {
  const args = staged
    ? ['diff', '--cached', '--name-only', '--diff-filter=d', '-z']
    : ['ls-files', '--cached', '--others', '--exclude-standard', '-z'];
  return execFileSync('git', args, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })
    .split('\0')
    .filter((path) => path !== '' && existsSync(path));
}

export function readSource(path) {
  const source = readFileSync(path, 'utf8');
  const generated =
    generatedPaths.some((pattern) => pattern.test(path)) ||
    generatedHeader.test(source.slice(0, 400));
  return { source, generated };
}
