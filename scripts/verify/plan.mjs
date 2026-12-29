const bundles = { darwin: 'app', linux: 'deb' };

export function plan({ base, platform }) {
  return [
    [{ name: 'install', commands: ['pnpm install --frozen-lockfile'] }],
    [
      {
        name: 'commit-messages',
        commands: [`node scripts/check-commit.mjs --range ${base}..HEAD`],
      },
      { name: 'comments', commands: ['pnpm check:comments'] },
      { name: 'file-size', commands: ['pnpm check:size'] },
      { name: 'packages', commands: ['pnpm check:packages'] },
      { name: 'server-tidy', commands: ['make -C server tidy'], needs: ['make', 'go'] },
      {
        name: 'apps-lint',
        commands: ['pnpm turbo run lint'],
        environment: { TURBO_CONCURRENCY: '2' },
        cost: 2,
      },
      {
        name: 'apps-types',
        commands: ['pnpm turbo run typecheck'],
        environment: { TURBO_CONCURRENCY: '2' },
        cost: 2,
      },
      { name: 'apps-expo', commands: ['pnpm --filter @tsynapse/mobile check:expo'] },
      {
        name: 'apps-hermes',
        commands: ['pnpm --filter @tsynapse/mobile check:hermes'],
        cost: 3,
      },
      { name: 'format', commands: ['pnpm format:check'] },
      {
        name: 'apps-test',
        commands: ['pnpm turbo run test'],
        environment: {
          TURBO_CONCURRENCY: '1',
          APP_TEST_HELPERS: '4',
          FAILED_TESTS: '.verify/failed-tests',
        },
        cost: 9,
        minutes: 40,
        again: true,
      },
      { name: 'server-lint', commands: ['make -C server lint'], needs: ['make', 'go'], cost: 5 },
      { name: 'apps-build', commands: ['pnpm turbo run build'], cost: 3, again: true },
      { name: 'server-cross', commands: ['make -C server cross'], needs: ['make', 'go'], cost: 3 },
      {
        name: 'server-vulnerabilities',
        commands: ['make -C server vuln'],
        needs: ['make', 'go'],
        cost: 2,
      },
      { name: 'shell', commands: ['pnpm check:shell'], needs: ['go'] },
      {
        name: 'powershell',
        commands: ['pnpm check:powershell'],
        needs: ['docker'],
        workflow: 'powershell.yml',
      },
      { name: 'workflows', commands: ['pnpm check:workflows'], needs: ['go'] },
      {
        name: 'secrets',
        commands: [
          'go -C server tool -modfile=tools/gitleaks.mod gitleaks git --log-opts=HEAD --redact --no-banner ..',
        ],
        needs: ['go'],
      },
    ],
    [{ name: 'scripts', commands: ['pnpm check:scripts'], again: true }],
    [
      {
        name: 'server-test',
        commands: ['make -C server test'],
        needs: ['make', 'go', 'compiler', 'postgres'],
        chance: ['server/bin/failed-by-chance.txt'],
        again: true,
      },
    ],
    [
      {
        name: 'server-monterey',
        commands: ['make -C server monterey'],
        needs: ['make', 'go', 'compiler', 'postgres'],
        chance: [
          'server/bin/monterey/failed-by-chance.txt',
          'server/bin/monterey/failed-by-chance-intel.txt',
        ],
        again: true,
      },
    ],
    [
      {
        name: 'scrolling',
        commands: ['pnpm --filter @tsynapse/mobile check:scrolling'],
        needs: ['chrome'],
        again: true,
      },
    ],
    [
      {
        name: 'accessibility',
        commands: ['pnpm --filter @tsynapse/mobile check:accessibility'],
        needs: ['chrome'],
        again: true,
      },
    ],
    [
      {
        name: 'states',
        commands: ['pnpm --filter @tsynapse/mobile check:states'],
        needs: ['chrome'],
        again: true,
      },
    ],
    [
      {
        name: 'desktop',
        commands: [
          `pnpm --filter @tsynapse/desktop app:debug --bundles ${bundles[platform]}`,
          'pnpm --filter @tsynapse/desktop rust:check',
        ],
        needs: ['go', 'cargo', 'webview'],
        workflow: 'desktop.yml',
        heavy: true,
        minutes: 45,
      },
    ],
    [
      {
        name: 'android',
        commands: ['pnpm --filter @tsynapse/mobile test:android'],
        needs: ['android', 'java'],
        workflow: 'android.yml',
        heavy: true,
        minutes: 60,
      },
    ],
    [
      {
        name: 'server-generated',
        commands: ['make -C server current'],
        needs: ['make', 'go'],
      },
    ],
    [
      {
        name: 'client-generated',
        commands: ['pnpm --filter @tsynapse/api generate', 'git diff --exit-code -- packages/api'],
      },
    ],
  ];
}
