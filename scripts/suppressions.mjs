const notes = {
  kt: /@(?:file:)?Suppress(?:Lint|Warnings)?\b/g,
  java: /@Suppress(?:Lint|Warnings)\b/g,
  rs: /#!?\[(?:cfg_attr\([^\]]*,\s*)?(?:allow|expect)\(/g,
  xml: /\btools:ignore\b/g,
};

export const known = {
  'apps/desktop/src-tauri/src/center.rs': 1,
  'apps/mobile/modules/sprite/android/src/main/java/expo/modules/sprite/SpriteView.kt': 2,
};

export const mayHold = (path) => path.split('.').at(-1) in notes;

function inCode(path, source) {
  return [...source.matchAll(notes[path.split('.').at(-1)])].map(
    ({ index }) => source.slice(0, index).split('\n').length,
  );
}

export function findSuppressions(path, source, most = known[path] ?? 0) {
  const lines = inCode(path, source);
  return lines.length > most
    ? lines.map((line) => `${path}:${line}: switches a check off. Fix what the check found.`)
    : [];
}
