import { standardTexts } from './texts.mjs';

const library = /^[ |+\\]*--- (?:.* -> )?([^\s:]+:[^\s:]+)(?::| -> |$)/;
const halfOfLibrary = /-(android|jvm)$/;

export function librariesIn(report) {
  const lines = report.split('\n').filter((line) => !line.includes(' -> project '));
  return new Set(lines.map((line) => library.exec(line)?.[1]).filter(Boolean));
}

function refuseMissing(contained, named) {
  const missing = [...contained].filter(
    (name) => !named.has(name) && !named.has(name.replace(halfOfLibrary, '')),
  );
  if (missing.length > 0) {
    throw new Error(`no license is known for ${missing.join(', ')} in the Android app`);
  }
}

function textOf({ content, name, spdxId, url }) {
  const [standard] = standardTexts(spdxId);
  return content?.trim() || standard || `${name}: ${url}`;
}

export function worksInAndroid({ libraries, licenses }, contained) {
  if (contained.size === 0) throw new Error('Gradle names no library of the Android app');
  refuseMissing(contained, new Set(libraries.map(({ uniqueId }) => uniqueId)));
  return libraries.map(({ uniqueId, artifactVersion, website, licenses: names }) => {
    const terms = names.map((name) => licenses[name]);
    if (terms.length === 0) throw new Error(`${uniqueId} in the Android app names no license`);
    return {
      name: uniqueId,
      version: artifactVersion,
      terms: terms.map(({ spdxId, name }) => spdxId ?? name).join(' AND '),
      source: website,
      texts: terms.map(textOf),
    };
  });
}
