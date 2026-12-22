import { execFile } from 'node:child_process';
import { accessSync, constants, existsSync } from 'node:fs';
import { connect } from 'node:net';
import { homedir } from 'node:os';
import { delimiter, join } from 'node:path';

const database = 'postgres://127.0.0.1:54820';
const oldestJava = 17;
const patience = 5_000;

const dropped = /^(TSYN_|TURBO_|FORCE_COLOR$)/;
const repository =
  /^GIT_(ALTERNATE_OBJECT_DIRECTORIES|COMMON_DIR|DIR|INDEX_FILE|NAMESPACE|OBJECT_DIRECTORY|PREFIX|WORK_TREE)$/;
const kept = 'TSYN_TEST_DATABASE_URL';
const settings = {
  CI: 'true',
  EXPO_NO_DOTENV: '1',
  GIT_TERMINAL_PROMPT: '0',
  GOFLAGS: '-count=1',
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
  return { ...environment, ...settings, PATH: path, ...(android && { ANDROID_HOME: android }) };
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
    .map((folder) => join(folder, name))
    .find(isProgram);
}

async function missingJava(environment) {
  const program = environment.JAVA_HOME
    ? join(environment.JAVA_HOME, 'bin/java')
    : findProgram('java', environment);
  if (!program || !isProgram(program)) {
    return `Java ${oldestJava} is not installed, or JAVA_HOME does not lead to it`;
  }
  const answer = await new Promise((resolve) => {
    execFile(program, ['-version'], { env: environment, timeout: patience }, (error, out, text) =>
      resolve(error ? '' : text),
    );
  });
  const [, version] = /version "(\d+)/.exec(answer) ?? [];
  if (Number(version) >= oldestJava) return undefined;
  return `Java ${oldestJava} or newer is needed, ${program} is ${version ?? 'not usable'}`;
}

function missingAndroid({ ANDROID_HOME: sdk }) {
  if (!sdk) return 'the Android SDK is not installed, or ANDROID_HOME is not set';
  return existsSync(sdk) ? undefined : `ANDROID_HOME is ${sdk}, which does not exist`;
}

function missingPostgres(environment) {
  const { hostname, port } = new URL(environment[kept] || database);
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

const special = { android: missingAndroid, java: missingJava, postgres: missingPostgres };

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
