import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { computerWith, refused, succeeded } from './testing/computer.mjs';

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

test('the status says how much room Docker takes for this hub alone', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({
    room: [
      'image tsynapse-hub v1 460MB',
      'image tsynapse-hub v0 540.5MB',
      'image postgres 18-alpine 449MB',
      'image postgres 17-alpine 430MB',
      'image game latest 9.2GB',
      'volume tsynapse_database - 1.5GB',
      'volume tsynapse_files - 20.5kB',
      'volume game_database - 7GB',
    ],
  });
  assert.match(
    succeeded(computer.hub('status')),
    /^tsynapse: Docker holds 2\.9 GB for it: 1\.0 GB of releases, 449 MB of Postgres and 1\.5 GB of data$/m,
  );
});

test('the status of a hub does not need the answer about the room', async (t) => {
  const computer = await computerWith(t, 'v1');
  assert.match(succeeded(computer.hub('status')), /Docker does not say how much room/);
});
