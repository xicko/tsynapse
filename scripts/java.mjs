import { spawnSync } from 'node:child_process';
import { existsSync, readdirSync, realpathSync } from 'node:fs';
import { delimiter, dirname, join } from 'node:path';

const oldest = 17;
const patience = 5_000;
const usualFolders = [
  { folder: '/usr/lib/jvm', inside: '' },
  { folder: '/Library/Java/JavaVirtualMachines', inside: 'Contents/Home' },
  { folder: '/opt/homebrew/opt', inside: '', name: /^openjdk/ },
  { folder: '/usr/local/opt', inside: '', name: /^openjdk/ },
];

function usualHomes() {
  return usualFolders.flatMap(({ folder, inside, name = /./ }) =>
    existsSync(folder)
      ? readdirSync(folder)
          .filter((entry) => name.test(entry))
          .sort((one, other) => one.localeCompare(other, 'en', { numeric: true }))
          .map((entry) => join(folder, entry, inside))
      : [],
  );
}

function homesOnPath(path = '') {
  const folders = path.split(delimiter).filter(Boolean);
  return ['java', 'javac'].flatMap((name) => {
    const program = folders.map((folder) => join(folder, name)).find((file) => existsSync(file));
    return program ? [dirname(dirname(realpathSync(program)))] : [];
  });
}

function look(home, environment) {
  const program = join(home, 'bin', 'java');
  if (!existsSync(program)) return { problem: `there is no Java in ${home}` };
  const { stderr, status } = spawnSync(program, ['-XshowSettings:properties', '-version'], {
    encoding: 'utf8',
    env: environment,
    timeout: patience,
  });
  const version = Number(/version "(\d+)/.exec(stderr ?? '')?.[1] ?? 0);
  if (status !== 0 || version === 0) return { problem: `${program} is not usable` };
  if (version < oldest) return { problem: `${program} is Java ${version}` };
  const own = /^ *java\.home = (.+)$/m.exec(stderr)?.[1].trim() ?? home;
  if (existsSync(join(own, 'bin', 'javac'))) return { home: own };
  return { problem: `${program} has no compiler, which a JDK has` };
}

export function findJava(environment = process.env, usual = usualHomes()) {
  const chosen = environment.JAVA_HOME;
  const homes = chosen ? [chosen] : [...homesOnPath(environment.PATH), ...usual];
  const problems = [];
  for (const home of new Set(homes)) {
    const { home: found, problem } = look(home, environment);
    if (found) return { home: found };
    problems.push(problem);
  }
  const [reason = 'none was found'] = problems;
  const wanted = `a JDK of Java ${oldest} or newer is needed, and ${reason}`;
  return { problem: chosen ? `${wanted}. JAVA_HOME leads there` : wanted };
}
