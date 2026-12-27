import { spawnSync } from 'node:child_process';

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

const versionOf = (file) => /(\d+)[^/]*\.sql$/.exec(file)?.[1] ?? '';

const isOnMain = (file) =>
  `${file}: is on main, so a hub may have run it already, and none runs it twice. ` +
  'Take the change back and write a new migration.';

const problemOfTime = (file, twin) => {
  const reason = twin ? `has the time of ${twin}` : 'has a time without seconds';
  return (
    `${file}: ${reason}. Two branches that think of a time think of the same one. ` +
    'Give it the time of now: date +%Y%m%d%H%M%S'
  );
};

export function findWrongMigrations(folder) {
  const git = (...given) => {
    const { status, stdout } = spawnSync('git', given, { cwd: folder, encoding: 'utf8' });
    return status === 0 ? stdout.trim() : undefined;
  };
  const filesOf = (...given) =>
    git(...given, '--', migrations)
      .split('\n')
      .filter(Boolean);
  const base = git('merge-base', 'HEAD', 'origin/main');
  if (!base) return undefined;
  const against = ['diff', '--name-only', '--no-renames'];
  const all = filesOf('ls-files');
  const unlikeMain = new Set(filesOf(...against, 'origin/main'));
  return [
    ...filesOf(...against, '--diff-filter=MDT', base)
      .filter((file) => unlikeMain.has(file))
      .map(isOnMain),
    ...filesOf(...against, '--diff-filter=A', 'origin/main').flatMap((file) => {
      const version = versionOf(file);
      const twin = all.find((other) => other !== file && versionOf(other) === version);
      return twin || version.endsWith('00') ? [problemOfTime(file, twin)] : [];
    }),
  ];
}
