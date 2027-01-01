import { existsSync, readdirSync } from 'node:fs';
import { join, posix } from 'node:path';

const rules = ['commit-messages', 'comments', 'file-size'];
const appPackages = {
  'apps/desktop': ['lint', 'test'],
  'apps/mobile': ['lint', 'typecheck', 'test'],
  'packages/api': ['lint', 'typecheck', 'test'],
  'packages/ui': ['lint', 'typecheck', 'test'],
};
const withTests = ['server-test', 'apps-test', 'scripts', 'desktop', 'android'];
const readOtherFolders = ['apps/desktop', 'packages/api'];
const otherSystems = 'PLATFORMS=darwin/arm64 windows/amd64';
const ofAllPackages = /^(package\.json|pnpm-lock\.yaml|pnpm-workspace\.yaml|turbo\.json)$/;
const ofAllLint =
  /^(eslint\.config\.mjs|scripts\/lint\/.+|packages\/ui\/src\/theme\/values\.json)$/;
const ofAllMobileTests = /^apps\/mobile\/(package\.json|[^/]+\.config\.js)$/;
const mobilePrograms = /^apps\/mobile\/(app\.config\.js|app\.json|(modules|plugins|scripts)\/)/;
const withTexts = /^(apps\/mobile|packages\/ui)\/src\/(?!.+\.test\.).+\.(po|ts|tsx)$/;
const translations =
  /^(apps\/mobile\/src\/language\/.+\.po|apps\/desktop\/src-tauri\/src\/words\/.+\.rs|server\/internal\/wording\/.+\.json)$/;
const ownTexts =
  /^(apps\/desktop\/src-tauri\/src\/words\/.+\.rs|apps\/mobile\/modules\/.+\/strings\.xml|server\/internal\/wording\/.+\.json)$/;
const ofServerLint = /^server\/(\.golangci\.yml|go\.mod|Makefile|tools\/golangci-lint\.(mod|sum))$/;
const ofServerLibraries = /^server\/go\.(mod|sum)$/;
const ofServerModules = /^server\/((monterey\/)?go\.(mod|sum)|Makefile)$/;
const ofServerQueries =
  /^server\/(sqlc\.yaml|Makefile|tools\/sqlc\.(mod|sum)|.+\.sql|.+\/store\/.+)$/;
const ofWorkflows = /^(\.github\/|server\/tools\/actionlint\.)/;
const ofPackages = /^pnpm-(lock|workspace)\.yaml$/;
const wholeProgram = './cmd/tsyn';
const translatedAnswers = './internal/wording';
const answers = /^server\/.+(?<!_test)\.go$/;
const migrations = 'server/internal/database/migrations';
const programs = /^(deploy|scripts)\/.+\.(cjs|js|mjs)$/;
const shell = /(\.sh|(^|\/)[^./]+|^\.(editorconfig|shellcheckrc)|^scripts\/check-shell\.mjs)$/;
const ofDocuments = /(\.md|_test\.go)$/;
const ofSecurityRules =
  /(^docs\/.+\.md|_test\.go|\/src\/test\/.+\.kt|\.test(\.web)?\.(tsx?|mjs)|\.rs)$/;
const ofContract = /^packages\/api\/openapi\.json$/;
const powerShell = /(\.ps1|^scripts\/check-powershell\.mjs)$/;
const linted = /\.(cjs|js|jsx|mjs|ts|tsx)$/;
const imported = /\.(js|json|jsx|ts|tsx)$/;
const strictly = ['--no-warn-ignored', '--max-warnings', '0'];

const nameOf = (path) => `@tsynapse/${posix.basename(path)}`;
const has = (path, task) => appPackages[path].includes(task);
const inPackage = (path, ...command) => ['pnpm', '--filter', nameOf(path), 'exec', ...command];

function turbo(task, paths) {
  const tasks = paths.filter((path) => has(path, task)).map((path) => `${nameOf(path)}#${task}`);
  return tasks.length > 0 ? [['pnpm', 'turbo', 'run', ...tasks]] : [];
}

function read(files, root) {
  const present = files.filter((file) => existsSync(join(root, file)));
  return {
    present,
    touches: (...folders) =>
      folders.some((folder) => files.some((file) => file.startsWith(`${folder}/`))),
    matches: (pattern) => files.some((file) => pattern.test(file)),
    inside: (folder, pattern) =>
      present
        .filter((file) => file.startsWith(`${folder}/`) && pattern.test(file))
        .map((file) => file.slice(folder.length + 1)),
  };
}

function findGoPackages(files, root) {
  const holdsGo = (path) =>
    existsSync(join(root, path)) &&
    readdirSync(join(root, path)).some((name) => name.endsWith('.go'));
  const found = new Set();
  for (const file of files.filter((path) => path.startsWith('server/'))) {
    let path = posix.dirname(file.replace(/\/testdata\/.*/, '/testdata'));
    while (path !== 'server' && !holdsGo(path)) path = posix.dirname(path);
    if (path !== 'server') found.add(path.replace('server', '.'));
  }
  return found;
}

function checkServer(files, root, newImports) {
  const { touches, matches } = read(files, root);
  const packages = findGoPackages(files, root);
  const tested = new Set(packages);
  if (packages.size > 0 || matches(ofServerLibraries)) tested.add(wholeProgram);
  if (matches(answers)) tested.add(translatedAnswers);
  if (touches('deploy')) tested.add('./internal/programs');
  const inspected = [...packages].sort().join(' ');
  const chosen = [...tested].sort().join(' ');
  const make = ['make', '-C', 'server'];
  const some = inspected && !matches(ofServerLint);
  const ofLint = some ? [`PACKAGES=${inspected}`, 'MONTEREY_SYSTEMS=darwin'] : [];
  const contract = { commands: [[...make, 'current-contract']] };
  return {
    'server-test': chosen && { commands: [[...make, 'test', `PACKAGES=${chosen}`]], cost: 4 },
    'server-tidy': (newImports || matches(ofServerModules)) && {},
    'server-lint': touches('server') && {
      change: (command) => [...command.split(' '), ...ofLint],
      cost: 3,
    },
    'server-cross': touches('server') && { commands: [[...make, 'cross', otherSystems]], cost: 2 },
    'server-generated':
      touches('server', 'packages/api') && (matches(ofServerQueries) ? {} : contract),
    'client-generated': touches('server', 'packages/api') && {},
  };
}

function testMobile({ matches, inside }) {
  if (matches(ofAllPackages) || matches(ofAllMobileTests)) return turbo('test', ['apps/mobile']);
  const changed = inside('apps/mobile', imported);
  const beside = ['--passWithNoTests', '--filter=../../scripts/verify/beside.cjs'];
  const programs = ['scripts/*.test.mjs', 'modules/*/*.test.mjs', 'plugins/*.test.mjs'];
  const texts = [
    matches(withTexts) && 'scripts/no-missing-text.test.mjs',
    matches(translations) && 'scripts/translations.test.mjs',
  ].filter(Boolean);
  const tested = matches(mobilePrograms) ? programs : texts;
  return [
    changed.length > 0 && ['jest', ...beside, '--findRelatedTests', ...changed],
    tested.length > 0 && ['node', '--test', ...tested],
  ]
    .filter(Boolean)
    .map((command) => inPackage('apps/mobile', ...command));
}

function lintPrograms({ present }) {
  const changed = present.filter((file) => programs.test(file));
  return changed.length > 0 ? [['pnpm', 'exec', 'eslint', ...strictly, ...changed]] : [];
}

function lintApps(change, paths) {
  if (change.matches(ofAllPackages) || change.matches(ofAllLint)) {
    return [['pnpm', 'turbo', 'run', 'lint']];
  }
  const packages = paths
    .filter((path) => has(path, 'lint'))
    .map((path) => [path, change.inside(path, linted)])
    .filter(([, changed]) => changed.length > 0)
    .map(([path, changed]) => inPackage(path, 'eslint', ...strictly, ...changed));
  return [...packages, ...lintPrograms(change)];
}

function checkApps(files, root) {
  const change = read(files, root);
  const all = Object.keys(appPackages);
  const touched = change.matches(ofAllPackages) ? all : all.filter((path) => change.touches(path));
  const typed = touched.some((path) => has(path, 'typecheck')) ? [...touched, 'apps/mobile'] : [];
  const others = change.touches('.github', 'server') ? readOtherFolders : [];
  const small = [...touched, ...others].filter((path) => path !== 'apps/mobile');
  const parts = {
    'apps-lint': lintApps(change, touched),
    'apps-types': turbo('typecheck', [...new Set(typed)]),
    'apps-test': [...turbo('test', [...new Set(small)]), ...testMobile(change)],
  };
  const settings = {
    'apps-lint': { cost: 2 },
    'apps-types': { cost: 2 },
    'apps-test': { cost: 5, environment: { TURBO_CONCURRENCY: '1' } },
  };
  return Object.fromEntries(
    Object.entries(parts).map(([name, commands]) => [
      name,
      commands.length > 0 && { commands, ...settings[name] },
    ]),
  );
}

function checkTheRest(files, root, base) {
  const { present, touches, matches } = read(files, root);
  const ofScripts = touches('.github', 'scripts');
  const scripts = [
    ofScripts && 'node --test scripts/**/*.test.mjs',
    !ofScripts && matches(ofDocuments) && 'node --test scripts/documents.test.mjs',
    !ofScripts && matches(ofSecurityRules) && 'node --test scripts/rules-in-documents.test.mjs',
    !ofScripts && matches(ofContract) && 'node --test scripts/contract/pages.test.mjs',
    !ofScripts && matches(ownTexts) && 'node --test scripts/lint-words.test.mjs',
    touches('deploy') && 'node --test deploy/**/*.test.mjs',
    touches(migrations) && 'pnpm check:contract',
  ].filter(Boolean);
  const format = ['pnpm', 'exec', 'prettier', '--check', '--ignore-unknown', ...present];
  return {
    ...Object.fromEntries(rules.map((name) => [name, {}])),
    format: matches(/^\.prettier/) ? {} : present.length > 0 && { commands: [format] },
    secrets: {
      change: (command) => command.replace('--log-opts=HEAD', `--log-opts=${base}..HEAD`),
    },
    scripts: scripts.length > 0 && { commands: scripts },
    packages: matches(ofPackages) && {},
    shell: matches(shell) && {},
    powershell: matches(powerShell) && {},
    workflows: matches(ofWorkflows) && {},
    desktop: touches('apps/desktop/src-tauri') && {},
    android: matches(/^apps\/mobile\/modules\/(lint\.gradle$|[^/]+\/android\/)/) && {},
  };
}

export function choosePartsFor(files, options) {
  const { root, base, onlyStatic = false, newPrograms = true, newImports = false } = options;
  const ofApps = newPrograms ? files : files.filter((file) => file !== 'package.json');
  const parts = {
    ...checkTheRest(files, root, base),
    ...checkServer(files, root, newImports),
    ...checkApps(ofApps, root),
  };
  return (check) => {
    const part = parts[check.name];
    if (part === undefined) return { reason: 'only in the full check' };
    if (!part) return { reason: 'nothing of it has changed', isUntouched: true };
    if (onlyStatic && withTests.includes(check.name)) return { reason: 'left to the quick check' };
    const { change, ...others } = part;
    const commands = change ? check.commands.map(change) : check.commands;
    return { check: { ...check, commands, ...others } };
  };
}
