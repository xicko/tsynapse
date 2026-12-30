const aboutSecurity = /^docs\/security(-of-agents)?\.md$/;
const aboutArchitecture = /^docs\/architecture\/[\w-]+\.md$/;
const secrecy =
  /\bonly (the|its) owner\b|\bnever (be )?(logged|stored|copied|affects?|increase|leaves?)\b|\b(not|neither) (stored|logged)\b|\bstays? on (the|that|its) computer\b|\bpasswords?\b|\bsecrets?\b|\bone login\b|\bpermissions of\b|\bprivate\b|\bstrangers?\b/i;
const limits = /^what .*\b(not|open|to do|still)\b[^.]*:/i;
const inBrackets = /\((`[^`]+`(?:,? (?:and )?`[^`]+`)*)\)/g;
const isTest = (name) => /^Test[A-Z]\w+$|\s|^[a-z\d]+(?:_[a-z\d]+){2,}$/.test(name);

export const hasRules = (file) => aboutSecurity.test(file) || aboutArchitecture.test(file);

const withoutMarks = (text) =>
  text
    .replace(/^(?:[-*]|\d+\.|\|)\s+/, '')
    .replaceAll(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replaceAll(/\*\*|`/g, '')
    .replaceAll(/\s+/g, ' ')
    .trim();

function* blocksOf(text) {
  const blocks = text
    .replaceAll(/^ *```[\s\S]*?^ *```$/gm, '')
    .split(/\n(?=\s*(?:[-*]|\d+\.) |#|\|)|\n\n+/);
  for (const [index, block] of blocks.entries()) {
    const isHead = block.startsWith('|') && /^\|[\s|:-]+\|$/.test(blocks[index + 1] ?? '');
    if (block.trim() && !isHead && !/^\|[\s|:-]+\|$/.test(block)) yield block.trim();
  }
}

export const testsIn = (text) =>
  Array.from(text.matchAll(inBrackets), ([, names]) =>
    Array.from(names.matchAll(/`([^`]+)`/g), ([, name]) => name),
  )
    .flat()
    .filter(isTest);

export function rulesIn(file, text) {
  const rules = [];
  let areLimits = false;
  for (const block of blocksOf(text)) {
    const words = withoutMarks(block);
    const isItem = /^(?:[-*]|\d+\.)\s/.test(block);
    const isPart = isItem || block.startsWith('|');
    if (!isItem) areLimits = !block.startsWith('#') && limits.test(words) && words.endsWith(':');
    if (block.startsWith('#') || areLimits || limits.test(words)) continue;
    const isRule = aboutSecurity.test(file)
      ? isPart || block.startsWith('**')
      : secrecy.test(words) && !/\]\([^)]*security(-of-agents)?\.md/.test(block);
    if (isRule) rules.push({ file, words, tests: testsIn(block) });
  }
  return rules;
}

const kinds = [
  { of: /^server\/.*_test\.go$/, names: /^func (Test\w+)\(/gm },
  { of: /\/src\/test\/.*\.kt$/, names: /\bfun `([^`]+)`/g },
  { of: /\.test(?:\.web)?\.(?:tsx?|mjs)$/, names: /\(\s*(['"`])((?:\\.|(?!\1)[^\\\n])+)\1\s*,/g },
  { of: /\.rs$/, names: /#\[(?:tokio::)?test\b[^\]]*\]\s*(?:#\[[^\]]*\]\s*)*(?:async )?fn (\w+)/g },
];

export const testsOf = (file, read) =>
  kinds
    .filter(({ of }) => of.test(file))
    .flatMap(({ names }) => Array.from(read(file).matchAll(names), (found) => found.at(-1)));

export function problemsOf({ rules, known, exceptions }) {
  const isExcepted =
    ({ file, words }) =>
    (start) =>
      start.file === file && words.startsWith(start.start);
  const silent = rules.filter(({ tests }) => tests.length === 0);
  return [
    ...silent
      .filter((rule) => !exceptions.some(isExcepted(rule)))
      .map(
        ({ file, words }) =>
          `${file} names no test for "${words.slice(0, 80)}". Put its name in brackets behind it, or say in scripts/rules-without-test.json why it has none`,
      ),
    ...rules.flatMap(({ file, tests }) =>
      tests.filter((name) => !known.has(name)).map((name) => `${file} names "${name}", no test`),
    ),
    ...exceptions
      .filter((exception) => silent.filter((rule) => isExcepted(rule)(exception)).length !== 1)
      .map(({ file, start }) => `${file} has no single rule without a test that begins "${start}"`),
  ];
}
