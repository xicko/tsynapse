import { spawnSync } from 'node:child_process';
import { accessSync, constants, existsSync } from 'node:fs';
import { connect } from 'node:net';
import { homedir } from 'node:os';
import { delimiter, join } from 'node:path';

import { missingWebView } from '../../deploy/release/targets.mjs';
import { findJava } from '../java.mjs';

const databases = {
  postgres: { setting: 'TSYN_TEST_DATABASE_URL', usual: 'postgres://127.0.0.1:54821' },
  database: { setting: 'TSYN_DATABASE_URL', usual: 'postgres://127.0.0.1:54820' },
};
const chrome = {
  darwin: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  linux: '/opt/google/chrome/chrome',
};
const endings = process.platform === 'win32' ? ['.exe', '.cmd'] : [''];
const patience = 5_000;

const dropped = /^(TSYN_|TURBO_|FORCE_COLOR$)/;
const repository =
  /^GIT_(ALTERNATE_OBJECT_DIRECTORIES|COMMON_DIR|DIR|INDEX_FILE|NAMESPACE|OBJECT_DIRECTORY|PREFIX|WORK_TREE)$/;
const kept = databases.postgres.setting;
const settings = {
  CI: 'true',
  EXPO_NO_DOTENV: '1',
  GIT_TERMINAL_PROMPT: '0',
  GOFLAGS: '-count=1 -trimpath',
  GRADLE_OPTS: '-Dorg.gradle.daemon=false',
  NO_COLOR: '1',
  TURBO_FORCE: 'true',
};

export function withoutRepository(given) {
  return Object.fromEntries(Object.entries(given).filter(([name]) => !repository.test(name)));
}

export function checkEnvironment(given, home = homedir()) {
  const environment = Object.fromEntries(
    Object.entries(withoutRepository(given)).filter(
      ([name]) => name === kept || !dropped.test(name),
    ),
  );
  const cargo = join(given.CARGO_HOME || join(home, '.cargo'), 'bin');
  const path = [given.PATH, cargo].filter(Boolean).join(delimiter);
  const sdk = ['Library/Android/sdk', 'Android/Sdk']
    .map((folder) => join(home, folder))
    .find((folder) => existsSync(folder));
  const android = given.ANDROID_HOME || sdk;
  const { home: java } = findJava({ ...environment, PATH: path });
  return {
    ...environment,
    ...settings,
    PATH: path,
    ...(android && { ANDROID_HOME: android }),
    ...(java && { JAVA_HOME: java }),
  };
}

function isProgram(path) {
  try {
    accessSync(path, constants.X_OK);
    return true;
  } catch {
    return false;
  }
}

function findProgram(name, environment) {
  return environment.PATH.split(delimiter)
    .filter(Boolean)
    .flatMap((folder) => endings.map((ending) => join(folder, `${name}${ending}`)))
    .find(isProgram);
}

function missingJava(environment) {
  return findJava(environment).problem;
}

function missingAndroid({ ANDROID_HOME: sdk }) {
  if (!sdk) return 'the Android SDK is not installed, or ANDROID_HOME is not set';
  return existsSync(sdk) ? undefined : `ANDROID_HOME is ${sdk}, which does not exist`;
}

function missingCompiler(environment) {
  const usual = process.platform === 'darwin' ? 'clang' : 'gcc';
  const [compiler] = (environment.CC || usual).split(' ');
  if (findProgram(compiler, environment)) return undefined;
  return `the C compiler ${compiler} is not installed, or not on the PATH`;
}

function missingCompose(environment) {
  const docker = findProgram('docker', environment);
  if (!docker) return undefined;
  const { status } = spawnSync(docker, ['compose', 'version'], { env: environment });
  if (status === 0) return undefined;
  return 'docker has no Compose plugin, see https://docs.docker.com/compose/install';
}

function missingDatabase({ setting, usual }, environment) {
  const address = environment[setting] || usual;
  const { hostname, port } = URL.canParse(address) ? new URL(address) : {};
  if (!hostname) return undefined;
  return new Promise((resolve) => {
    const socket = connect({ host: hostname, port: Number(port || 5432) });
    const finish = (problem) => {
      socket.destroy();
      resolve(problem);
    };
    const silent = `Postgres does not answer at ${hostname}:${port || 5432}, start it with pnpm server:db`;
    socket.setTimeout(patience, () => finish(silent));
    socket.once('error', () => finish(silent));
    socket.once('connect', () => finish(undefined));
  });
}

function missingChrome() {
  const program = chrome[process.platform];
  if (!program || existsSync(program)) return undefined;
  return 'Google Chrome is not installed, see https://www.google.com/chrome';
}

const special = {
  android: missingAndroid,
  chrome: missingChrome,
  compiler: missingCompiler,
  compose: missingCompose,
  database: (environment) => missingDatabase(databases.database, environment),
  java: missingJava,
  postgres: (environment) => missingDatabase(databases.postgres, environment),
  webview: () => missingWebView(),
};

export async function findMissing(needs, environment) {
  const answers = await Promise.all(
    needs.map((need) => {
      if (special[need]) return special[need](environment);
      return findProgram(need, environment)
        ? undefined
        : `${need} is not installed, or not on the PATH`;
    }),
  );
  return answers.filter(Boolean);
}
