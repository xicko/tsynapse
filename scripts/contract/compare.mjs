import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

import { hasFile } from '../last-release.mjs';

const oasdiff = 'github.com/oasdiff/oasdiff@v1.46.0';
const servedDays = 90;
const beside = (name) => fileURLToPath(new URL(name, import.meta.url));

export const contracts = [
  { name: 'the API', path: 'packages/api/openapi.json', levels: beside('api-levels.txt') },
  {
    name: 'the link of the nodes',
    path: 'server/internal/linkcontract/link.json',
    levels: beside('link-levels.txt'),
  },
];

export function compare({ folder, reference, path, levels, accepted = beside('accepted.txt') }) {
  if (!hasFile(folder, reference, path)) return { isNew: true };
  const { status, stdout, stderr, error } = spawnSync(
    'go',
    [
      ...['run', oasdiff, 'breaking', `${reference}:${path}`, path],
      ...['--severity-levels', levels, '--fail-on', 'WARN', '--color', 'never'],
      ...['--deprecation-days-stable', `${servedDays}`],
      ...['--err-ignore', accepted, '--warn-ignore', accepted],
    ],
    { cwd: folder, encoding: 'utf8' },
  );
  if (error) throw new Error(`Go could not be started: ${error.message}`);
  if (status === 0) return {};
  if (!stdout.trim()) throw new Error(`oasdiff failed:\n${stderr.trim()}`);
  return { breaks: stdout.trim() };
}
