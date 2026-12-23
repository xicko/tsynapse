import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const server = fileURLToPath(new URL('../../../server', import.meta.url));
const config = new URL('../src-tauri/tauri.conf.json', import.meta.url);

export function checkMinimum(programs) {
  const { minimumSystemVersion } = JSON.parse(readFileSync(config, 'utf8')).bundle.macOS;
  const parameters = ['run', './cmd/macos-minimum', minimumSystemVersion, ...programs];
  const { status, error } = spawnSync('go', parameters, { cwd: server, stdio: 'inherit' });
  if (error) console.error(`go could not be started: ${error.message}`);
  return status ?? 1;
}
