import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { parse } from 'yaml';

const text = readFileSync(new URL('compose.yml', import.meta.url), 'utf8');
const { services, volumes } = parse(text);

test('nothing of the hub is reachable but the port it opens itself', () => {
  for (const { ports, expose } of Object.values(services)) {
    assert.equal(ports, undefined);
    assert.equal(expose, undefined);
  }
  assert.equal(services.database.network_mode, 'none');
  assert.equal(services.database.command[0], 'postgres');
  assert.ok(services.database.command.includes('--listen-addresses='));
  assert.equal(services.hub.network_mode, 'host');
});

test('no password has a default', () => {
  assert.match(
    services.database.environment.POSTGRES_PASSWORD,
    /^\$\{TSYNAPSE_DATABASE_PASSWORD:\?/,
  );
  assert.doesNotMatch(text, /PASSWORD:?-/);
  assert.doesNotMatch(text, /auth.*trust|HOST_AUTH_METHOD/);
});

test('both services come back by themselves and say how they are', () => {
  for (const service of [services.database, services.hub]) {
    assert.equal(service.restart, 'unless-stopped');
    assert.ok(service.healthcheck.test);
    assert.deepEqual(service.logging, {
      driver: 'local',
      options: { 'max-size': '10m', 'max-file': '5' },
    });
  }
  assert.equal(services.hub.depends_on.database.condition, 'service_healthy');
});

test('Docker asks often while a service starts, and hardly ever afterwards', () => {
  const script = readFileSync(new URL('hub.sh', import.meta.url), 'utf8');
  const patience = Number(/--wait-timeout (\d+)/.exec(script)[1]);
  for (const { healthcheck } of [services.database, services.hub]) {
    assert.deepEqual([healthcheck.start_interval, healthcheck.interval], ['1s', '5m']);
    assert.ok(60 * parseInt(healthcheck.start_period, 10) > patience, healthcheck.start_period);
  }
});

test('the log of changes of the database has a limit for a small disk', () => {
  assert.deepEqual(services.database.command.slice(2), [
    '--max-wal-size=128MB',
    '--min-wal-size=32MB',
    '--wal-compression=zstd',
  ]);
});

test('the hub has no rights on its computer', () => {
  const { read_only, cap_drop, privileged, user, cap_add } = services.hub;
  assert.deepEqual([read_only, cap_drop], [true, ['ALL']]);
  assert.deepEqual([privileged, user, cap_add], [undefined, undefined, undefined]);
  assert.match(readFileSync(new URL('image.conf', import.meta.url), 'utf8'), /^USER 10001:10001$/m);
  const written = services.hub.volumes.filter((volume) => !volume.endsWith(':ro'));
  assert.deepEqual(written, ['files:/var/lib/tsynapse/files']);
  assert.ok(!text.includes('docker.sock'));
});

test('one command of the hub ends for good, and Docker keeps nothing that it prints', () => {
  const { extends: base, profiles, restart, healthcheck, logging, ...rest } = services.once;
  assert.deepEqual(base, { service: 'hub' });
  assert.deepEqual([profiles, restart, healthcheck], [['once'], 'no', { disable: true }]);
  assert.deepEqual(logging, { driver: 'none' });
  assert.deepEqual(rest, {});
  const script = readFileSync(new URL('hub.sh', import.meta.url), 'utf8');
  const runs = script.replaceAll(/\\\n */g, '').match(/compose run .*/g);
  assert.deepEqual(runs, ['compose run --rm -T --no-deps once "$@"']);
});

test('Postgres is one fixed image, so each release brings its repairs along', () => {
  assert.match(services.database.image, /^postgres:18-alpine@sha256:[0-9a-f]{64}$/);
});

test('the data outlives the containers', () => {
  assert.deepEqual(Object.keys(volumes).sort(), ['database', 'files', 'socket']);
  assert.ok(services.database.volumes.includes('database:/var/lib/postgresql'));
});
