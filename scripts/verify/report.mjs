import { readFile } from 'node:fs/promises';

const shownLines = 30;
const width = 23;

const seconds = (milliseconds) => `${(milliseconds / 1000).toFixed(1)} s`.padStart(8);

const isPrintedScreen = (line) => line.trimStart().startsWith('\u001b[');

async function lastLines(log) {
  const lines = (await readFile(log, 'utf8')).trimEnd().split('\n');
  return lines.filter((line) => !isPrintedScreen(line)).slice(-shownLines);
}

export function openReport(write) {
  const results = {
    passed: [],
    failed: [],
    skipped: [],
    untouched: [],
    byChance: [],
    onlyAlone: [],
  };
  let isOpen = true;
  const say = (line) => isOpen && write(`${line}\n`);
  const record = (list, name) => isOpen && list.push(name);
  const detail = (lines) => lines.forEach((line) => say(`       ${line}`));

  const tellFailure = async (word, name, reasons, { took = 0, log } = {}) => {
    const [first, ...others] = reasons;
    const shown = log ? await lastLines(log) : [];
    say(`${word.padEnd(7)}${name.padEnd(width)}${seconds(took)}  ${first}`);
    detail([...others, ...shown.map((line) => `| ${line}`)]);
    if (log) detail([`all of it: ${log}`]);
  };
  const pass = (name, took, byChance = [], note = '') => {
    record(results.passed, name);
    say(`PASS   ${name.padEnd(width)}${seconds(took)}${note}`);
    detail(byChance.map((test) => `failed by chance and passed alone: ${test}`));
    for (const test of byChance) record(results.byChance, test);
  };

  return {
    results,
    say,
    close: () => (isOpen = false),
    pass: (name, took, byChance) => pass(name, took, byChance),
    passAlone(name, took, byChance) {
      record(results.onlyAlone, name);
      pass(name, took, byChance, '  alone, after it failed beside others');
    },
    skip(name, reason, isUntouched = false) {
      record(isUntouched ? results.untouched : results.skipped, name);
      say(`SKIP   ${name.padEnd(width)}${reason}`);
    },
    failOnce: (name, [first, ...others], run) =>
      tellFailure('AGAIN', name, [`${first}, runs again alone at the end`, ...others], run),
    async fail(name, reasons, run) {
      record(results.failed, name);
      await tellFailure('FAIL', name, reasons, run);
    },
  };
}

const nameOf = ({ quick, onlyStatic }) => {
  if (onlyStatic) return 'STATIC CHECK';
  return quick ? 'QUICK CHECK' : 'VERIFY';
};

export function conclude(results, options) {
  const { passed, failed, skipped, untouched, byChance, onlyAlone } = results;
  const { stages, quick, tree, problem } = options;
  const name = nameOf(options);
  const settled = [...passed, ...failed, ...skipped, ...untouched];
  const open = stages
    .flat()
    .map(({ name }) => name)
    .filter((name) => !settled.includes(name));
  if (tree && !problem && failed.length === 0 && open.length === 0) {
    const notes = [
      `${passed.length} checks`,
      skipped.length > 0 && `${quick ? 'left out' : 'not needed'}: ${skipped.join(', ')}`,
      byChance.length > 0 && `failed by chance: ${byChance.join(', ')}`,
      onlyAlone.length > 0 && `failed beside others, passes alone: ${onlyAlone.join(', ')}`,
    ];
    return {
      passes: true,
      line: `${name} PASSED for tree ${tree}: ${notes.filter(Boolean).join(', ')}`,
    };
  }
  const reasons = [
    problem,
    failed.join(', '),
    open.length > 0 && `without a result: ${open.join(', ')}`,
  ];
  return { passes: false, line: `${name} FAILED: ${reasons.filter(Boolean).join('; ')}` };
}
