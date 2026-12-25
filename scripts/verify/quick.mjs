import { existsSync, readdirSync } from 'node:fs';
import { join, posix } from 'node:path';

const rules = ['commit-messages', 'comments', 'file-size', 'format', 'secrets'];
const packages = {
  'apps/desktop': ['lint', 'test'],
  'apps/mobile': ['lint', 'typecheck', 'test'],
  'packages/api': ['typecheck', 'test'],
  'packages/ui': ['lint', 'typecheck', 'test'],
};
const quickTests = ['apps/desktop', 'packages/api'];
const ofEveryPackage =
  /^(eslint\.config\.mjs|package\.json|pnpm-lock\.yaml|pnpm-workspace\.yaml|turbo\.json)$/;
const ofEveryMobileTest = /^apps\/mobile\/(package\.json|[^/]+\.config\.js)$/;
const mobilePrograms = /^apps\/mobile\/(app\.config\.js|app\.json|(modules|plugins|scripts)\/)/;
const script = /\.(js|json|jsx|ts|tsx)$/;
const inMobile = ['pnpm', '--filter', '@tsynapse/mobile', 'exec'];

const inFolder = (path) => (file) => file.startsWith(`${path}/`);
const matches = (pattern) => (file) => pattern.test(file);
const nameTask = (path, task) => `@tsynapse/${posix.basename(path)}#${task}`;
const turbo = (tasks) => (tasks.length > 0 ? [['pnpm', 'turbo', 'run', ...tasks]] : []);

function holdsGo(folder) {
  return existsSync(folder) && readdirSync(folder).some((name) => name.endsWith('.go'));
}

export function findGoPackages(changed, root) {
  const found = new Set();
  for (const file of changed.filter(inFolder('server'))) {
    let path = posix.dirname(file.replace(/\/testdata\/.*/, '/testdata'));
    while (path !== 'server' && !holdsGo(join(root, path))) path = posix.dirname(path);
    if (path !== 'server') found.add(path.replace('server', '.'));
  }
  if (changed.some(inFolder('deploy'))) found.add('./internal/programs');
  return [...found].sort();
}

function testMobile(changed, root) {
  if (changed.some(matches(ofEveryPackage)) || changed.some(matches(ofEveryMobileTest))) {
    return turbo([nameTask('apps/mobile', 'test')]);
  }
  const sources = changed
    .filter((file) => inFolder('apps/mobile')(file) && script.test(file))
    .filter((file) => existsSync(join(root, file)))
    .map((file) => file.replace('apps/mobile/', ''));
  const programs = ['scripts/*.test.mjs', 'modules/*/*.test.mjs', 'plugins/*.test.mjs'];
  const commands = [];
  if (sources.length > 0) {
    commands.push([...inMobile, 'jest', '--passWithNoTests', '--findRelatedTests', ...sources]);
  }
  if (changed.some(matches(mobilePrograms))) {
    commands.push([...inMobile, 'node', '--test', ...programs]);
  }
  return commands;
}

function checkApps(changed, root) {
  const everywhere = changed.some(matches(ofEveryPackage));
  const touched = Object.keys(packages).filter(
    (path) => everywhere || changed.some(inFolder(path)),
  );
  const other = ['.github', 'server'].some((path) => changed.some(inFolder(path)));
  const having = (task, paths) => paths.filter((path) => packages[path].includes(task));
  const tested = [...new Set([...touched, ...(other ? quickTests : [])])];
  const typed = touched.length > 0 ? having('typecheck', Object.keys(packages)) : [];
  return {
    inspect: turbo([
      ...having('lint', touched).map((path) => nameTask(path, 'lint')),
      ...typed.map((path) => nameTask(path, 'typecheck')),
    ]),
    test: [
      ...turbo(
        tested.filter((path) => path !== 'apps/mobile').map((path) => nameTask(path, 'test')),
      ),
      ...testMobile(changed, root),
    ],
  };
}

export function choosePartsFor(changed, root) {
  const goPackages = findGoPackages(changed, root);
  const { inspect, test } = checkApps(changed, root);
  const server = changed.some(inFolder('server'));
  const contract = server || changed.some(inFolder('packages/api'));
  const scripts = ['.github', 'deploy', 'scripts'].some((path) => changed.some(inFolder(path)));
  const parts = {
    ...Object.fromEntries(rules.map((name) => [name, {}])),
    'server-tidy': server && {},
    'server-lint': server && { cost: 3 },
    'server-cross': server && { cost: 2 },
    'server-test': goPackages.length > 0 && {
      commands: [['make', '-C', 'server', 'test', `PACKAGES=${goPackages.join(' ')}`]],
      cost: 4,
    },
    'server-generated': contract && {},
    'client-generated': contract && {},
    'apps-lint': inspect.length > 0 && { commands: inspect, cost: 3 },
    'apps-test': test.length > 0 && { commands: test, cost: 5 },
    scripts: scripts && {},
    desktop: changed.some(inFolder('apps/desktop/src-tauri')) && {},
    android: changed.some(matches(/^apps\/mobile\/modules\/[^/]+\/android\//)) && {},
  };
  return (check) => {
    const part = parts[check.name];
    if (part === undefined) return { reason: 'only in the full check' };
    return part ? { check: { ...check, ...part } } : { reason: 'nothing of it has changed' };
  };
}
