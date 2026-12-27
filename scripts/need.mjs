import { findMissing } from './verify/tools.mjs';

const missing = await findMissing(process.argv.slice(2), process.env);
for (const problem of missing) console.error(`did not run: ${problem}`);
process.exit(missing.length > 0 ? 1 : 0);
