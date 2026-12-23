import { statSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { checkMinimum } from './minimum.mjs';
import { finishedPrograms, isForMac, targetTriple } from './targets.mjs';

const triple = targetTriple({
  environment: process.env,
  platform: process.platform,
  arch: process.arch,
});

function builtAt(program) {
  return statSync(program, { throwIfNoEntry: false })?.mtimeMs ?? 0;
}

if (isForMac(triple)) {
  const programs = finishedPrograms({
    target:
      process.env.CARGO_TARGET_DIR ??
      fileURLToPath(new URL('../src-tauri/target', import.meta.url)),
    triple,
    debug: process.env.TAURI_ENV_DEBUG === 'true',
    builtAt,
  });
  process.exit(checkMinimum(programs));
}
