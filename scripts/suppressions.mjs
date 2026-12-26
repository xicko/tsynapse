const notes = {
  kt: /@(?:file:)?Suppress(?:Lint|Warnings)?\b/g,
  java: /@Suppress(?:Lint|Warnings)\b/g,
  rs: /#!?\[(?:cfg_attr\([^\]]*,\s*)?(?:allow|expect)\(/g,
  xml: /\btools:ignore\b/g,
};
const lists = /(^|\/)eslint-suppressions\.json$/;

export const known = {
  'apps/desktop/src-tauri/src/center.rs': 1,
  'apps/mobile/eslint-suppressions.json': 12,
  'apps/mobile/modules/sprite/android/src/main/java/expo/modules/sprite/SpriteView.kt': 2,
  'packages/ui/eslint-suppressions.json': 6,
};

export const mayHold = (path) => lists.test(path) || path.split('.').at(-1) in notes;

function inList(source) {
  return Object.values(JSON.parse(source))
    .flatMap((rules) => Object.values(rules))
    .reduce((sum, { count }) => sum + count, 0);
}

function inCode(path, source) {
  return [...source.matchAll(notes[path.split('.').at(-1)])].map(
    ({ index }) => source.slice(0, index).split('\n').length,
  );
}

export function findSuppressions(path, source, most = known[path] ?? 0) {
  if (lists.test(path)) {
    const count = inList(source);
    return count > most
      ? [`${path}: holds ${count} findings, and ${most} are known. Fix the new one.`]
      : [];
  }
  const lines = inCode(path, source);
  return lines.length > most
    ? lines.map((line) => `${path}:${line}: switches a check off. Fix what the check found.`)
    : [];
}
