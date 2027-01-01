import { spawnSync } from 'node:child_process';
import { createHash, randomBytes } from 'node:crypto';
import { existsSync } from 'node:fs';
import { chmod, copyFile, mkdir, readdir, readFile, rename, rm, writeFile } from 'node:fs/promises';
import { homedir } from 'node:os';
import { join } from 'node:path';

import { findJava } from '../../scripts/java.mjs';
import { licensesOfApp } from '../../scripts/licenses/app.mjs';
import { ask } from '../../scripts/licenses/ask.mjs';
import { partsInside, worksInArchives, worksInParts } from '../../scripts/licenses/inside.mjs';
import { librariesIn, worksInAndroid } from '../../scripts/licenses/maven.mjs';
import { worksInReactNative } from '../../scripts/licenses/react-native.mjs';
import { checkMap, checkPages } from './pages.mjs';
import { root, run } from './run.mjs';
import { refuseReadable, writeSecret } from './signing.mjs';
import { minutesSince2026 } from './versions.mjs';

const applicationId = 'com.xicko.tsynapse';
const alias = 'tsynapse';
const passwordVariable = 'TSYN_ANDROID_KEYSTORE_PASSWORD';
const fileName = 'tsynapse-android-arm64.apk';
const buildTools = ['apksigner', 'aapt2'];
const withoutIt = '--without-android leaves the app out';
const mobile = join(root, 'apps', 'mobile');
const generated = join(mobile, 'android');

export function findSdk(environment = process.env, home = homedir()) {
  const places = [
    environment.ANDROID_HOME,
    environment.ANDROID_SDK_ROOT,
    join(home, 'Library', 'Android', 'sdk'),
    join(home, 'Android', 'Sdk'),
  ];
  return places.find((place) => place && existsSync(join(place, 'platforms')));
}

export async function findBuildTool(sdk, name) {
  const folder = join(sdk, 'build-tools');
  const versions = existsSync(folder) ? await readdir(folder) : [];
  const newest = versions
    .filter((version) => /^\d+(\.\d+)*$/.test(version))
    .sort((one, other) => one.localeCompare(other, 'en', { numeric: true }))
    .map((version) => join(folder, version, name))
    .findLast((path) => existsSync(path));
  if (!newest) throw new Error(`${folder} has no ${name}. Install the build tools of Android`);
  return newest;
}

export async function checkAndroidTools(sdk, java = findJava()) {
  for (const tool of buildTools) await findBuildTool(sdk, tool);
  if (!java.home) throw new Error(`the Android app: ${java.problem}. ${withoutIt}`);
  return java.home;
}

function keytool(options, environment) {
  const { home, problem } = findJava();
  if (!home) throw new Error(`there is no key for the Android app: ${problem}. ${withoutIt}`);
  const { status, stdout, stderr, error } = spawnSync(join(home, 'bin', 'keytool'), options, {
    env: { ...process.env, ...environment },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  if (error || status !== 0) {
    const reason = error?.message ?? `${stdout}${stderr}`.trim();
    throw new Error(
      `keytool does not work, so there is no key for the Android app: ${reason}. ${withoutIt}`,
    );
  }
  return stdout;
}

export async function androidKey(folder) {
  const path = join(folder, 'android.keystore');
  const passwordPath = join(folder, 'android-password');
  const isNew = !existsSync(path);
  if (isNew) await writeSecret(passwordPath, `${randomBytes(32).toString('base64url')}\n`);
  else if (!existsSync(passwordPath)) {
    throw new Error(`${passwordPath} is missing, and ${path} opens only with it`);
  }
  await refuseReadable(passwordPath);
  const password = (await readFile(passwordPath, 'utf8')).trim();
  const access = ['-keystore', path, '-storepass:env', passwordVariable, '-alias', alias];
  if (isNew) await createKeystore(path, password);
  await refuseReadable(path);
  const certificate = keytool(['-exportcert', ...access], { [passwordVariable]: password });
  return {
    isNew,
    certificate: createHash('sha256').update(certificate).digest('hex'),
    environment: {
      TSYN_ANDROID_KEYSTORE: path,
      TSYN_ANDROID_KEY_ALIAS: alias,
      [passwordVariable]: password,
    },
  };
}

async function createKeystore(path, password) {
  const unfinished = `${path}.new`;
  await rm(unfinished, { force: true });
  const kind = ['-storetype', 'PKCS12', '-keyalg', 'RSA', '-keysize', '4096', '-validity', '36500'];
  keytool(
    [
      '-genkeypair',
      ...['-keystore', unfinished, '-storepass:env', passwordVariable, '-alias', alias],
      ...['-dname', 'CN=tsynapse'],
      ...kind,
    ],
    { [passwordVariable]: password },
  );
  await chmod(unfinished, 0o600);
  await rename(unfinished, path);
}

async function addLicenses(gradle, environment) {
  const report = [':app:dependencies', '--configuration', 'releaseRuntimeClasspath'];
  const definitions = [':app:exportLibraryDefinitions', '-PaboutLibraries.exportVariant=release'];
  const options = ['-p', generated, ...report, ...definitions, '--no-daemon'];
  const contained = ask(gradle, options, { folder: root, environment });
  const app = join(generated, 'app');
  const found = join(app, 'build', 'generated', 'aboutLibraries', 'aboutlibraries.json');
  const described = JSON.parse(await readFile(found, 'utf8'));
  const names = librariesIn(contained);
  const works = [
    ...worksInAndroid(described, names),
    ...worksInArchives(described.libraries),
    ...worksInParts(root, partsInside(names)),
    ...worksInReactNative(root),
  ];
  const assets = join(app, 'src', 'main', 'assets');
  await mkdir(assets, { recursive: true });
  await writeFile(join(assets, 'licenses.txt'), licensesOfApp(root, works));
}

export async function buildAndroid({ sdk, java, key, engine, version, builtAt, folder }) {
  const versionCode = minutesSince2026(builtAt);
  console.log(`build ${fileName}`);
  const environment = {
    ...key.environment,
    ANDROID_HOME: sdk,
    JAVA_HOME: java,
    CI: '1',
    NODE_ENV: 'production',
    TSYN_ANDROID_VERSION_CODE: String(versionCode),
    TSYN_RELEASE: version,
  };
  const expo = ['--filter', '@tsynapse/mobile', 'exec', 'expo'];
  run('pnpm', [...expo, 'prebuild', '--platform', 'android', '--no-install', '--clean'], {
    environment,
  });
  const gradle = join(generated, 'gradlew');
  await addLicenses(gradle, environment);
  const only = '-PreactNativeArchitectures=arm64-v8a';
  run(gradle, ['-p', generated, ':app:assembleRelease', only, '--no-daemon'], { environment });
  const built = join(generated, 'app', 'build', 'outputs', 'apk', 'release', 'app-release.apk');
  await checkApk(built, { sdk, versionCode, version, certificate: key.certificate });
  await checkMap(built);
  await checkPages(built, { engine, generated });
  await copyFile(built, join(folder, fileName));
  await rm(generated, { recursive: true, force: true });
  return {
    name: fileName,
    os: 'android',
    arch: 'arm64',
    bundle: 'apk',
    versionCode,
    certificate: key.certificate,
  };
}

export async function checkApk(path, { sdk, versionCode, version, certificate }) {
  const apksigner = await findBuildTool(sdk, 'apksigner');
  const signers = [
    ...run(apksigner, ['verify', '--print-certs', path], { read: true }).matchAll(
      /certificate SHA-256 digest: ([0-9a-f]{64})/g,
    ),
  ].map(([, digest]) => digest);
  if (signers.length === 0 || signers.some((signer) => signer !== certificate)) {
    throw new Error('the Android app is signed with another key than that of the release');
  }
  const aapt = await findBuildTool(sdk, 'aapt2');
  const [described] = run(aapt, ['dump', 'badging', path], { read: true }).split('\n');
  const wanted = `package: name='${applicationId}' versionCode='${versionCode}' versionName='${version}'`;
  if (!described.startsWith(wanted)) {
    throw new Error(`the Android app describes itself as ${described}, not as ${wanted}`);
  }
}

export function hasPushMessages() {
  return existsSync(join(mobile, 'google-services.json'));
}
