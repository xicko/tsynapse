import { spawnSync } from 'node:child_process';
import { basename } from 'node:path';

const module = 'github.com/xicko/tsynapse';
const migrations = 'server/internal/database/migrations';
const ofTests = /_test\.go$|test\//;
const mayKnow = /^server\/(cmd|internal\/hub)\//;
const registers = /\bcore\.Operation\(/;
const importLine = new RegExp(`"${module}/server/internal/(\\w+)(/store)?"`);

const featureAt = (file) => /^server\/internal\/(\w+)\/[^/]+\.go$/.exec(file)?.[1];

export function findForbiddenImports(sources) {
  const programs = [...sources].filter(([file]) => !ofTests.test(file));
  const features = new Set(
    programs.filter(([, source]) => registers.test(source)).map(([file]) => featureAt(file)),
  );
  return programs
    .filter(([file]) => !mayKnow.test(file))
    .flatMap(([file, source]) =>
      source.split('\n').flatMap((line, index) => {
        const name = importLine.exec(line)?.[1];
        if (!features.has(name) || file.startsWith(`server/internal/${name}/`)) return [];
        return [
          `${file}:${index + 1}: imports the feature ${name}. Only internal/hub and cmd know ` +
            'features. Put a small interface into internal/core and connect both in internal/hub.',
        ];
      }),
    );
}

const isOnMain = (file) =>
  `${file}: is on main, so a hub may have run it already, and none runs it twice. ` +
  'Take the change back and write a new migration.';

export function findMiscounted(files, ofMain = []) {
  const days = new Map();
  for (const file of files) {
    const [day, number] = [basename(file).slice(0, 8), Number(basename(file).slice(8, 14))];
    days.set(day, [...(days.get(day) ?? []), { file, number, isNew: !ofMain.includes(file) }]);
  }
  return [...days].flatMap(([day, given]) => {
    let count = 0;
    const strays = given
      .toSorted((one, other) => one.number - other.number || one.isNew - other.isNew)
      .filter(({ number }) => number !== count + 1 || !(count += 1));
    return strays.map(({ file }) => {
      const free = `${day}${String((count += 1)).padStart(6, '0')}`;
      return (
        `${file}: its number has to be ${free}. The migrations of a day are counted from ` +
        '000001, in the order in which they come to main. No name carries a time of day.'
      );
    });
  });
}

export function checkMigrations(folder) {
  const git = (...given) => {
    const { status, stdout } = spawnSync('git', given, { cwd: folder, encoding: 'utf8' });
    return status === 0 ? stdout.trim() : undefined;
  };
  const filesOf = (...given) =>
    git(...given, '--', migrations)
      .split('\n')
      .filter(Boolean);
  const listed = (tree) => filesOf('ls-tree', '-r', '--name-only', tree);
  const present = filesOf('ls-files');
  const base = git('merge-base', 'HEAD', 'origin/main');
  if (!base) return { isCompared: false, wrong: findMiscounted(present) };
  const miscounted = findMiscounted(present, listed('origin/main'));
  if (findMiscounted(listed(base)).length > 0) return { isCompared: false, wrong: miscounted };
  const against = ['diff', '--name-only', '--no-renames'];
  const unlikeMain = new Set(filesOf(...against, 'origin/main'));
  const changed = filesOf(...against, '--diff-filter=MDT', base);
  return {
    isCompared: true,
    wrong: [...changed.filter((file) => unlikeMain.has(file)).map(isOnMain), ...miscounted],
  };
}
