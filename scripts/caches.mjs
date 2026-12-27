import { homedir, platform } from 'node:os';
import { join } from 'node:path';

export function cachesFolder({
  system = platform(),
  home = homedir(),
  environment = process.env,
} = {}) {
  if (system === 'darwin') return join(home, 'Library', 'Caches');
  return environment.XDG_CACHE_HOME || join(home, '.cache');
}
