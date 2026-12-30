import { randomBytes } from 'node:crypto';
import {
  appendFileSync,
  cpSync,
  existsSync,
  readFileSync,
  renameSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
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

function programsOf(version) {
  return join(folder, 'images', version);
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

async function runOnce(version, [action, ...options]) {
  if (action === 'migrate') return migrate(version);
  if (action === 'backups') {
    for (const name of Object.keys(state.kept).sort().reverse()) console.log(`${name}  1 MB`);
    return;
  }
  if (action === 'backup') return backup(version, options);
  if (action !== 'restore') return stop(`unknown: ${action}`);
  const name = options[options.indexOf('--kept') + 1];
  const saved = options.includes('--kept') ? state.kept[name] : await text(process.stdin);
  if (state.running) stop('the database is in use');
  if (!saved?.startsWith('{')) stop('this is not a backup');
  const data = JSON.parse(saved);
  if (data.schema > schemaOf(version)) stop('a newer version saved this');
  if (data.damaged && !options.includes('--without-missing')) stop('a file is damaged');
  state.data = { notes: data.notes, schema: schemaOf(version) };
}

async function backup(version, options) {
  const keepsBackups = !state.older.includes(version);
  if (options.length > 0 && !keepsBackups) stop('flag provided but not defined');
  if (options.includes('--help')) return console.error('  -keep reason');
  if (options.includes('--size')) return console.log(state.size);
  if (!state.data) stop('there is nothing to save');
  refuseNewer(version);
  const saved = JSON.stringify(state.data);
  if (options.includes('--keep')) {
    if (state.slowBackup) {
      writeFileSync(join(folder, 'saving'), '');
      await pause(60_000);
    }
    if (state.failBackup) stop('the disk is full');
    const at = new Date()
      .toISOString()
      .replace(/\.\d+/, '')
      .replaceAll(/(?<=T.*):/g, '');
    const name = `tsynapse-${at}-${options.at(-1)}.tar`;
    state.kept[name] = saved;
    return console.log(name);
  }
  process.stdout.write(saved);
  if (state.slowBackup) await pause(60_000);
  if (state.failBackup) stop('the disk is full');
}

async function compose() {
  const version = process.env.TSYNAPSE_VERSION;
  const file = optionAfter('--file');
  if (!existsSync(file)) stop(`no ${file}`);
  const [action, ...rest] = words.slice(words.indexOf('--file') + 2);
  if (action === 'run') return runOnce(version, rest.slice(rest.indexOf('once') + 1));
  if (action === 'exec') {
    if (!state.running) stop('service "hub" is not running');
    console.log(`${rest.join(' ')} of ${state.running}`);
  }
  if (action === 'ps' && rest.includes('--quiet') && state.hub) console.log(state.hub.id);
  if (action === 'ps' && rest.includes('--format') && state.hub) console.log(stateOfHub());
  if (action === 'logs' && state.hub) console.log(`what ${state.hub.version} said`);
  if (action === 'stop') state.running = null;
  if (action === 'down') {
    state.running = null;
    state.hub = null;
    if (rest.includes('--volumes')) state.data = null;
  }
  if (action === 'up' && rest.at(-1) !== 'database') {
    migrate(version);
    startHub(version);
    save();
    if (state.broken.includes(version)) stop('the hub is not healthy');
    state.running = version;
  }
}

function stateOfHub() {
  if (state.running) return 'running';
  return state.broken.includes(state.hub.version) ? 'restarting' : 'exited';
}

function startHub(version) {
  const settings = readFileSync(join(optionAfter('--project-directory'), 'hub.env'), 'utf8');
  if (state.hub?.version === version && state.hub.settings === settings) return;
  state.hub = { id: randomBytes(4).toString('hex'), version, settings };
}

function pack() {
  if (state.fullDisk) stop('no space left on device');
  const postgres = words[words.indexOf('--entrypoint') + 2];
  if (!imagesOfPostgres().includes(postgres)) appendFileSync(postgresPath, `${postgres}\n`);
  process.stdout.write(optionAfter('--volume').replace(/:\/release:ro$/, ''));
}

async function importImage() {
  const release = await text(process.stdin);
  const id = randomBytes(32).toString('hex');
  if (release) cpSync(join(release, 'programs'), programsOf(id), { recursive: true });
  state.loose.push(id);
  console.log(`sha256:${id}`);
}

function tagImage(id, version) {
  state.loose = state.loose.filter((loose) => loose !== id);
  if (state.images.includes(version)) state.loose.push(`replaced ${version}`);
  else state.images.push(version);
  rmSync(programsOf(version), { recursive: true, force: true });
  renameSync(programsOf(id), programsOf(version));
}

const postgresPath = join(folder, 'postgres');
const imagesOfPostgres = () => readFileSync(postgresPath, 'utf8').split('\n').filter(Boolean);

function changePostgres(image) {
  const others = imagesOfPostgres().filter((one) => one !== image);
  if (others.length === imagesOfPostgres().length) stop(`no image ${image}`);
  if (action === 'rm') writeFileSync(postgresPath, others.map((one) => `${one}\n`).join(''));
  else if (optionAfter('--format').includes('Tags')) console.log(state.tagged);
  else console.log(image.split('@').at(-1));
}

function changeImages() {
  const version = words.at(-1).split(':')[1];
  if (action === 'prune') {
    if (state.stuck.length > 0) stop('a prune operation is already running');
    state.loose = [];
  } else if (!state.images.includes(version)) {
    stop(`no image ${version}`);
  } else if (action === 'rm') {
    if ([...state.stuck, ...Object.values(state.opened)].includes(version))
      stop('image is being used by a stopped container');
    state.images = state.images.filter((image) => image !== version);
  }
}

const [command, action] = words;
if (command === 'run') {
  pack();
  process.exit();
}
if (command === 'info') {
  if (state.forbidden) stop('permission denied');
  if (state.stopped) stop('Cannot connect to the Docker daemon');
  console.log(words.at(-1).includes('Security') ? state.security : 'aarch64');
} else if (command === 'version') {
  console.log(state.engine);
} else if (command === 'import') {
  await importImage();
} else if (command === 'tag') {
  tagImage(action.replace('sha256:', ''), words.at(-1).split(':')[1]);
} else if (command === 'system') {
  if (!state.room) stop('the daemon is busy');
  console.log(state.room.join('\n'));
} else if (command === 'create') {
  const version = words.at(-1).split(':')[1];
  if (state.unreadable) stop(`no image ${version}`);
  if (state.opened[optionAfter('--name')]) stop('this name is in use');
  state.opened[optionAfter('--name')] = version;
} else if (command === 'rm') {
  if (!state.opened[action]) stop(`no container ${action}`);
  delete state.opened[action];
} else if (command === 'cp') {
  const [container, path] = action.split(':');
  if (path !== '/usr/share/tsynapse/programs') stop(`no ${path}`);
  cpSync(programsOf(state.opened[container]), words.at(-1), { recursive: true });
} else if (command === 'image' && words.at(-1).startsWith('postgres:')) {
  changePostgres(words.at(-1));
} else if (command === 'image') {
  changeImages();
} else if (command === 'compose' && action === 'version') {
  if (state.withoutCompose) stop('unknown command: docker compose');
} else if (command === 'compose') {
  await compose();
}
save();
