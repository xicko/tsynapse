import { parseArgs } from 'node:util';

import { addSpare, dropKey, knownKeys, shortName } from './keys.mjs';
import { root } from './run.mjs';
import { ownFolder, prepareOwnFolder } from './signing.mjs';

async function show(own) {
  const { signing, keys } = await knownKeys(own);
  console.log('These keys may sign your releases:');
  for (const key of keys) {
    console.log(`  ${shortName(key)}  ${key === signing ? 'signs now' : 'spare'}`);
  }
  if (keys.length === 1)
    console.log('\nThere is no spare key. To make one: pnpm release:keys --spare');
}

async function makeSpare(own) {
  const { folder, isNew, publicKey } = await addSpare(own, root);
  console.log(
    [
      isNew
        ? `The spare key ${shortName(publicKey)} is in ${folder}`
        : `The spare key ${shortName(publicKey)} was made before and is still in ${folder}`,
      'Move that folder to a place away from this computer, and not beside the copy of the first key.',
      'Your computers learn about it with the next release. Until then only the present key counts.',
    ].join('\n'),
  );
}

async function drop(own, start) {
  const dropped = await dropKey(own, start);
  console.log(
    [
      `${shortName(dropped)} may not sign from the next release on.`,
      'Your computers follow with that release. One with a tsyn that knows no lists of keys yet needs',
      'the command of “Add a computer” once.',
    ].join('\n'),
  );
}

try {
  const { values } = parseArgs({
    options: { spare: { type: 'boolean' }, drop: { type: 'string' } },
  });
  if (values.spare && values.drop !== undefined) throw new Error('use --spare or --drop');
  const own = await prepareOwnFolder(ownFolder(), root);
  if (values.spare) await makeSpare(own);
  else if (values.drop !== undefined) await drop(own, values.drop);
  else await show(own);
} catch (error) {
  console.error(`release: ${error.message}`);
  process.exitCode = 1;
}
