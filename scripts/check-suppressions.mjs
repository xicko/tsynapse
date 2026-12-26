import { readSource, trackedFiles } from './files.mjs';
import { findSuppressions, mayHold } from './suppressions.mjs';

const found = trackedFiles()
  .filter(mayHold)
  .flatMap((path) => findSuppressions(path, readSource(path).source));

for (const line of found) console.error(line);
if (found.length > 0) {
  console.error(
    'When there is no other way, raise the number in scripts/suppressions.mjs and give the reason in the commit.',
  );
}
process.exit(found.length > 0 ? 1 : 0);
