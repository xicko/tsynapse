export function worksInAndroid({ libraries, licenses }) {
  if (libraries.length === 0) throw new Error('Gradle names no library of the Android app');
  return libraries.map(({ uniqueId, artifactVersion, website, licenses: names }) => {
    const terms = names.map((name) => licenses[name]);
    return {
      name: uniqueId,
      version: artifactVersion,
      terms: terms.map(({ spdxId, name }) => spdxId ?? name).join(' AND '),
      source: website,
      texts: terms.map(({ content, name, url }) => content?.trim() || `${name}: ${url}`),
    };
  });
}
