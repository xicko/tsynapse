import { lastRelease } from '../last-release.mjs';
import { compare, contracts } from './compare.mjs';

export function checkContracts(folder) {
  const release = lastRelease(folder);
  if (!release) return { said: ['There is no release and no main branch to compare with.'] };
  const { name: reference, isMarked } = release;
  const said = isMarked ? [] : [`No release is marked here, so ${reference} takes its place.`];
  const broken = [];
  for (const { name, path, levels } of contracts) {
    const { isNew, breaks } = compare({ folder, reference, path, levels });
    if (breaks) broken.push(`${name} no longer serves ${reference}:\n\n${breaks}\n`);
    else said.push(`${name} ${isNew ? 'is new since' : 'still serves'} ${reference}`);
  }
  if (broken.length > 0) broken.push('docs/versions.md says how something is added and removed.');
  return { said, broken };
}
