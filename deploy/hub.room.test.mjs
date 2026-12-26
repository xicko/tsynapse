import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { mkdirSync, writeFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { gzipSync } from 'node:zlib';

import { Computer, login, succeeded } from './testing/computer.mjs';

const megabyte = 1e6;
const units = { B: 1, kB: 1e3, MB: megabyte, GB: 1e9 };
const hasDocker = spawnSync('docker', ['version']).status === 0;
const skip = !hasDocker && 'NOT TESTED: Docker does not answer on this computer';

function docker(...words) {
  return execFileSync('docker', words, { encoding: 'utf8' }).trim();
}

function linesOf(output) {
  return output.split('\n').filter(Boolean);
}

function bytesOf(size) {
  const [, number, unit] = /^([\d.]+)(\w+)$/.exec(size);
  return number * units[unit];
}

function buildCache() {
  const format = '{{range .BuildCache}}{{println .ID .Size .Description}}{{end}}';
  return linesOf(docker('system', 'df', '-v', '--format', format)).map((line) => {
    const [id, size, ...description] = line.split(' ');
    return { id, size: bytesOf(size), description: description.join(' ') };
  });
}

function buildAnotherProject(test, folder) {
  const before = new Set(buildCache().map(({ id }) => id));
  mkdirSync(folder);
  writeFileSync(join(folder, 'Dockerfile'), 'FROM scratch\nCOPY game /another-project\n');
  writeFileSync(join(folder, 'game'), randomBytes(megabyte));
  const image = docker('build', '--quiet', folder);
  const own = buildCache().filter(({ id }) => !before.has(id));
  test.after(() => {
    docker('image', 'rm', image);
    for (const { id } of own) docker('builder', 'prune', '--force', '--filter', `id=${id}`);
  });
  return own.map(({ id }) => id);
}

function computerWithRealImages(test, versions) {
  const computer = new Computer(test);
  computer.change({ images: versions });
  const { PATH, DOCKER_CONFIG = join(homedir(), '.docker') } = process.env;
  const real = `PATH='${PATH}' DOCKER_CONFIG='${DOCKER_CONFIG}' exec docker "$@"`;
  computer.replaceTool(
    'docker',
    (pretended) => `case $1 in compose | info | version) ${pretended} ;; esac\n${real}`,
  );
  test.after(() => {
    for (const version of versions) spawnSync('docker', ['image', 'rm', `tsynapse-hub:${version}`]);
  });
  return computer;
}

async function install(computer, version) {
  const folder = await computer.release(version, {
    files: { 'tsyn-linux-arm64.gz': gzipSync(randomBytes(4 * megabyte)) },
  });
  succeeded(computer.run(join(folder, 'hub.sh'), ['install', login]));
}

function roomOf(versions) {
  const format = '{{range .Images}}{{println .Repository .Tag .Size}}{{end}}';
  const images = linesOf(docker('system', 'df', '-v', '--format', format))
    .map((line) => line.split(' '))
    .filter(([repository, tag]) => repository === 'tsynapse-hub' && versions.includes(tag));
  const cache = buildCache().filter(({ description }) => description.includes('tsynapse'));
  return [...images.map(([, , size]) => bytesOf(size)), ...cache.map(({ size }) => size)].reduce(
    (sum, size) => sum + size,
    0,
  );
}

function namesOf(...numbers) {
  const run = randomBytes(4).toString('hex');
  return numbers.map((number) => `test-${run}-${number}`);
}

test(
  'three updates take no more room than two, and the cache of another project stays',
  {
    skip,
  },
  async (t) => {
    const versions = namesOf(1, 2, 3);
    const computer = computerWithRealImages(t, versions);
    const another = buildAnotherProject(t, join(computer.folder, 'game'));
    assert.ok(another.length > 0);
    const before = roomOf(versions);
    const taken = [];
    for (const version of versions) {
      await install(computer, version);
      taken.push(roomOf(versions) - before);
    }
    const [first, second, third] = taken;
    assert.ok(first > 4 * megabyte && second > 1.9 * first, `${taken}`);
    assert.ok(third < second + megabyte / 10, `${taken}`);
    const left = new Set(buildCache().map(({ id }) => id));
    assert.deepEqual(
      another.filter((id) => !left.has(id)),
      [],
    );
  },
);

test('the image holds the release and the rights that the hub needs', { skip }, async (t) => {
  const [version] = namesOf(1);
  const computer = computerWithRealImages(t, [version]);
  await install(computer, version);
  const image = `tsynapse-hub:${version}`;
  const { User, Entrypoint, Cmd, Env } = JSON.parse(
    docker('image', 'inspect', '--format', '{{json .Config}}', image),
  );
  assert.deepEqual([User, Entrypoint, Cmd], ['10001:10001', ['tsyn'], ['hub']]);
  assert.ok(Env.includes('TSYN_LISTEN=tailscale:7420'));
  const container = docker('create', image);
  const held = execFileSync('sh', ['-c', `docker export ${container} | tar -tvf -`], {
    encoding: 'utf8',
  });
  docker('rm', container);
  for (const line of [
    /^drwx------ .*10001.* var\/lib\/tsynapse\/files\/$/m,
    /^-rw-r--r-- .* usr\/share\/tsynapse\/programs\/tsyn-linux-arm64\.gz$/m,
    /^-rw-r--r-- .* usr\/share\/tsynapse\/programs\/programs\.json$/m,
    /^-rw-r--r-- .* usr\/share\/tsynapse\/web\/index\.html$/m,
    /^-rw-r--r-- .* etc\/ssl\/certs\/ca-certificates\.crt$/m,
    /^-rwxr-xr-x .* 4000000 .* usr\/bin\/tsyn$/m,
  ])
    assert.match(held, line);
});
