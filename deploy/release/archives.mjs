import { readdir, rm, stat } from 'node:fs/promises';
import { join } from 'node:path';

const keptOfEachKind = 2;

const archiveName = /^tsynapse-(macos-)?(.+)\.tar\.gz$/;
const publicationName = /^github-(.+)$/;

async function newestFirst(folder, names) {
  const dated = await Promise.all(
    names.map(async (name) => ({ name, writtenAt: (await stat(join(folder, name))).mtimeMs })),
  );
  return dated.sort((one, other) => other.writtenAt - one.writtenAt).map(({ name }) => name);
}

export async function forgetOldReleases(folder) {
  const names = await readdir(folder);
  const archives = names.filter((name) => archiveName.test(name));
  const isForMacos = (name) => Boolean(archiveName.exec(name)[1]);
  const kept = [];
  for (const kind of [true, false]) {
    const ofKind = archives.filter((name) => isForMacos(name) === kind);
    kept.push(...(await newestFirst(folder, ofKind)).slice(0, keptOfEachKind));
  }
  const versions = new Set(kept.map((name) => archiveName.exec(name)[2]));
  const publications = names.filter((name) => publicationName.test(name));
  const forgotten = [
    ...archives.filter((name) => !kept.includes(name)),
    ...publications.filter((name) => !versions.has(publicationName.exec(name)[1])),
  ];
  for (const name of forgotten) await rm(join(folder, name), { recursive: true });
  return forgotten;
}
