import assert from 'node:assert/strict';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { writeChecksums } from './release/contents.mjs';
import { computerWith, refused, succeeded } from './testing/computer.mjs';

const checksumOf = (letter) => `sha256:${letter.repeat(64)}`;

async function installWith(computer, version, letter) {
  const folder = await computer.release(version);
  const file = join(folder, 'compose.yml');
  const wanted = `18-alpine@${checksumOf(letter)}`;
  writeFileSync(file, readFileSync(file, 'utf8').replace(/18-alpine@sha256:\w+/, wanted));
  await writeChecksums(folder);
  succeeded(computer.run(join(folder, 'hub.sh'), ['install']));
  return `postgres:${wanted}`;
}

test('the image that an installation replaces does not stay', async (t) => {
  const computer = await computerWith(t, 'v1');
  succeeded(computer.run(join(computer.folder, 'tsynapse-v1', 'hub.sh'), ['install']));
  assert.deepEqual(computer.docker.images, ['v1']);
  assert.deepEqual(computer.docker.loose, []);
});

test('a release that Docker cannot put together changes nothing and leaves nothing', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ fullDisk: true });
  refused(await computer.install('v2'), /no space left on device\n.*the image was not built/s);
  const { running, images, loose } = computer.docker;
  assert.deepEqual([running, images, loose], ['v1', ['v1'], []]);
  assert.equal(computer.setting('TSYNAPSE_VERSION'), 'v1');
  assert.equal(existsSync(join(computer.home, 'releases', 'v2')), false);
});

test('an old version that cannot be removed does not fail the update, and the next one tries again', async (t) => {
  const computer = await computerWith(t, 'v1', 'v2');
  computer.change({ stuck: ['v1'] });
  const output = succeeded(await computer.install('v3'));
  assert.match(output, /did not remove the old version v1\. The next update tries it again/);
  assert.equal(computer.docker.running, 'v3');
  assert.deepEqual(computer.docker.images, ['v1', 'v2', 'v3']);
  computer.change({ stuck: [] });
  succeeded(await computer.install('v4'));
  assert.deepEqual(computer.docker.images, ['v3', 'v4']);
  assert.equal(existsSync(join(computer.home, 'releases', 'v1')), false);
});

test('an old Postgres goes with the last release that used it', async (t) => {
  const computer = await computerWith(t);
  const first = await installWith(computer, 'v1', 'a');
  const second = await installWith(computer, 'v2', 'b');
  assert.deepEqual(computer.postgres, [first, second]);
  await installWith(computer, 'v3', 'b');
  assert.deepEqual(computer.postgres, [second]);
});

test('a Postgres that somebody else fetched by its name stays', async (t) => {
  const computer = await computerWith(t);
  const first = await installWith(computer, 'v1', 'a');
  const second = await installWith(computer, 'v2', 'b');
  computer.change({ tagged: '[postgres:18-alpine]' });
  await installWith(computer, 'v3', 'b');
  assert.deepEqual(computer.postgres, [first, second]);
});

test('the status says how much disk space this hub alone takes', async (t) => {
  const computer = await computerWith(t, 'v1');
  const usedPostgres = computer.postgres[0].split('sha256:')[1].slice(0, 12);
  computer.change({
    room: [
      'image tsynapse-hub v1 460MB aaaaaaaaaaaa',
      'image tsynapse-hub v0 540.5MB bbbbbbbbbbbb',
      `image postgres <none> 449MB ${usedPostgres}`,
      'image postgres 17-alpine 430MB cccccccccccc',
      'image game latest 9.2GB dddddddddddd',
      'volume tsynapse_database - 1.5GB',
      'volume tsynapse_files - 20.5kB',
      'volume game_database - 7GB',
    ],
  });
  assert.match(
    succeeded(computer.hub('status')),
    /^tsynapse: the hub takes 2\.9 GB of disk space: 1\.0 GB for releases, 449 MB for Postgres and 1\.5 GB for data$/m,
  );
});

test('the status of a hub does not need the answer about the disk space', async (t) => {
  const computer = await computerWith(t, 'v1');
  assert.match(succeeded(computer.hub('status')), /Docker does not say how much disk space/);
});
