import { execFileSync } from 'node:child_process';
import { globSync, readFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';

const known = {
  dav1d: ['dav1d', 'BSD-2-Clause', 'https://code.videolan.org/videolan/dav1d'],
  giflib: ['giflib', 'MIT', 'https://giflib.sourceforge.net'],
  libavif: ['libavif', 'BSD-2-Clause', 'https://github.com/AOMediaCodec/libavif'],
  libcxx: ['libc++', 'Apache-2.0 WITH LLVM-exception', 'https://libcxx.llvm.org'],
  'libjpeg-turbo': ['libjpeg-turbo', 'IJG AND BSD-3-Clause', 'https://libjpeg-turbo.org'],
  libwebp: ['libwebp', 'BSD-3-Clause', 'https://chromium.googlesource.com/webm/libwebp'],
  libyuv: ['libyuv', 'BSD-3-Clause', 'https://chromium.googlesource.com/libyuv/libyuv'],
  zstd: ['Zstandard', 'BSD-3-Clause', 'https://github.com/facebook/zstd'],
};

const inEveryApp = ['libcxx'];
const inside = {
  'com.facebook.fresco:animated-gif': ['giflib'],
  'com.facebook.fresco:nativeimagetranscoder': ['libjpeg-turbo'],
  'com.facebook.fresco:webpsupport': ['libjpeg-turbo', 'libwebp'],
  'com.squareup.zstd:zstd-kmp': ['zstd'],
  'org.aomedia.avif.android:avif': ['dav1d', 'libavif', 'libyuv'],
};

const ownList = 'third_party_licenses';
const gradleHome = () => process.env.GRADLE_USER_HOME ?? join(homedir(), '.gradle');

export function partsInside(names) {
  const plain = new Set([...names].map((name) => name.replace(/-android$/, '')));
  const found = Object.entries(inside).flatMap(([name, parts]) => (plain.has(name) ? parts : []));
  return [...new Set([...inEveryApp, ...found])].sort();
}

export function worksInParts(root, parts) {
  return parts.map((key) => {
    const [name, terms, source] = known[key];
    const text = readFileSync(join(root, 'scripts', 'licenses', 'inside', `${key}.txt`), 'utf8');
    return { name, terms, source, texts: [text.trim()] };
  });
}

export function worksInList(places, texts) {
  return Object.entries(JSON.parse(places)).map(([name, { start, length }]) => ({
    name,
    texts: [
      texts
        .subarray(start, start + length)
        .toString('utf8')
        .trim(),
    ],
  }));
}

export function onceEach(works) {
  const longestFirst = works.toSorted((one, other) => other.texts[0].length - one.texts[0].length);
  const byName = new Map();
  for (const work of longestFirst) if (!byName.has(work.name)) byName.set(work.name, work);
  return [...byName.values()];
}

function archivesOf({ uniqueId, artifactVersion }, home) {
  const folder = join(home, 'caches', 'modules-2', 'files-2.1', ...uniqueId.split(':'));
  return globSync(join(folder, artifactVersion, '*', '*.aar'));
}

function readFrom(archive, name) {
  return execFileSync('unzip', ['-p', archive, name], { maxBuffer: 64 * 1024 * 1024 });
}

export function worksInArchives(libraries, home = gradleHome()) {
  const archives = libraries.flatMap((library) => archivesOf(library, home));
  if (archives.length === 0) {
    throw new Error(`${home} has no library of the Android app, so nothing says what is in them`);
  }
  const listed = archives.flatMap((archive) => {
    const names = execFileSync('unzip', ['-Z1', archive], { encoding: 'utf8' }).split('\n');
    if (!names.includes(`${ownList}.json`)) return [];
    return worksInList(readFrom(archive, `${ownList}.json`), readFrom(archive, `${ownList}.txt`));
  });
  return onceEach(listed);
}
