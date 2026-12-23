import { appendFileSync, existsSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { text } from 'node:stream/consumers';
import { setTimeout as pause } from 'node:timers/promises';

const folder = process.env.FAKE_DOCKER;
const statePath = join(folder, 'state.json');
const state = JSON.parse(readFileSync(statePath, 'utf8'));
const words = process.argv.slice(2);
appendFileSync(join(folder, 'calls'), `${words.join(' ')}\n`);

function stop(reason) {
  console.error(reason);
  process.exit(1);
}

function optionAfter(name) {
  return words[words.indexOf(name) + 1];
}

function schemaOf(version) {
  return state.schemas[version] ?? 1;
}

function save() {
  writeFileSync(statePath, JSON.stringify(state));
}

function refuseNewer(version) {
  if ((state.data?.schema ?? 0) > schemaOf(version)) stop('a newer version changed this database');
}

function migrate(version) {
  if (!state.images.includes(version)) stop(`no image ${version}`);
  const settings = readFileSync(join(optionAfter('--project-directory'), 'hub.env'), 'utf8');
  if (settings.includes('nonsense')) stop('nonsense is not a capability');
  if (state.unfit.includes(version)) stop('the migration failed');
  refuseNewer(version);
  if (state.halfFit.includes(version)) {
    state.data.schema = schemaOf(version);
    save();
    stop('the second migration failed');
  }
  state.data = { notes: [], ...state.data, schema: schemaOf(version) };
}

async function runOnce(version, [action]) {
  if (action === 'migrate') return migrate(version);
  if (action === 'backup') {
    if (!state.data) stop('there is nothing to save');
    refuseNewer(version);
    process.stdout.write(JSON.stringify(state.data));
    if (state.slowBackup) await pause(60_000);
    if (state.failBackup) stop('the disk is full');
    return;
  }
  if (action === 'import-tsync') {
    if (words.includes('--apply')) state.data.notes.push('from tsync');
    return;
  }
  if (action !== 'restore') return stop(`unknown: ${action}`);
  const saved = await text(process.stdin);
  if (state.running) stop('the database is in use');
  if (!saved.startsWith('{')) stop('this is not a backup');
  const data = JSON.parse(saved);
  if (data.schema > schemaOf(version)) stop('a newer version saved this');
  state.data = { ...data, schema: schemaOf(version) };
}

async function compose() {
  const version = process.env.TSYNAPSE_VERSION;
  const file = optionAfter('--file');
  if (!existsSync(file)) stop(`no ${file}`);
  const [action, ...rest] = words.slice(words.indexOf('--file') + 2);
  if (action === 'run') return runOnce(version, rest.slice(rest.indexOf('once') + 1));
  if (action === 'stop') state.running = null;
  if (action === 'down') {
    state.running = null;
    if (rest.includes('--volumes')) state.data = null;
  }
  if (action === 'up' && rest.at(-1) !== 'database') {
    migrate(version);
    if (state.broken.includes(version)) stop('the hub is not healthy');
    state.running = version;
  }
}

const [command, action] = words;
if (command === 'info') {
  if (state.forbidden) stop('permission denied');
  console.log(words.at(-1).includes('Security') ? state.security : 'aarch64');
} else if (command === 'version') {
  console.log(state.engine);
} else if (command === 'build') {
  state.images.push(optionAfter('--tag').split(':')[1]);
} else if (command === 'image' && action === 'rm') {
  const removed = words.at(-1).split(':')[1];
  state.images = state.images.filter((image) => image !== removed);
} else if (command === 'compose' && action !== 'version') {
  await compose();
}
save();
