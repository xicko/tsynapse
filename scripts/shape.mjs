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

export function findChangedMigrations(folder) {
  const git = (...given) => {
    const { status, stdout } = spawnSync('git', given, { cwd: folder, encoding: 'utf8' });
    return status === 0 ? stdout.trim() : undefined;
  };
  const base = git('merge-base', 'HEAD', 'origin/main');
  if (!base) return undefined;
  const changed = ['diff', '--name-only', '--no-renames', '--diff-filter=MDT', base];
  return git(...changed, '--', migrations)
    .split('\n')
    .filter(Boolean)
    .map(
      (file) =>
        `${file}: is on main, so a hub may have run it already, and none runs it twice. ` +
        'Take the change back and write a new migration.',
    );
}
