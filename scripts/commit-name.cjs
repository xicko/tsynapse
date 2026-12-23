const { spawnSync } = require('node:child_process');

const format = ['--format=%cd-%h', '--date=format-local:%Y-%m-%d', '--abbrev=12'];

module.exports.commitName = (folder = __dirname) => {
  const { status, stdout } = spawnSync('git', ['log', '-1', ...format], {
    cwd: folder,
    encoding: 'utf8',
    env: { ...process.env, TZ: 'UTC' },
    stdio: ['ignore', 'pipe', 'ignore'],
  });
  return status === 0 ? stdout.trim() || undefined : undefined;
};
