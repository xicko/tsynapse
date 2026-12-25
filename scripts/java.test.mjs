import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { findJava } from './java.mjs';

function computer(t) {
  const folder = realpathSync(mkdtempSync(join(tmpdir(), 'tsynapse-java-')));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return (name, version, { compiler = true, home } = {}) => {
    const own = join(folder, name);
    mkdirSync(join(own, 'bin'), { recursive: true });
    const lines = [`    java.home = ${home ?? own}`, `openjdk version "${version}"`];
    const source = `#!/bin/sh\nprintf '%s\\n' ${lines.map((line) => `'${line}'`).join(' ')} >&2\n`;
    writeFileSync(join(own, 'bin', 'java'), source, { mode: 0o755 });
    if (compiler) writeFileSync(join(own, 'bin', 'javac'), '#!/bin/sh\n', { mode: 0o755 });
    return own;
  };
}

const pathOf = (...homes) => ({ PATH: homes.map((home) => join(home, 'bin')).join(':') });

test('a Java without a compiler gives way to one that has it', (t) => {
  const java = computer(t);
  const bare = java('java-21', '21.0.10', { compiler: false });
  const whole = java('java-17', '17.0.21');
  assert.deepEqual(findJava(pathOf(bare), [bare, whole]), { home: whole });
  assert.deepEqual(findJava(pathOf(bare, whole), []), { home: whole });
  assert.match(findJava(pathOf(bare), []).problem, /Java 17 or newer .*java-21.* no compiler/);
});

test('the Java on the PATH comes before the others', (t) => {
  const java = computer(t);
  const [first, second] = [java('one', '25'), java('two', '17.0.1')];
  assert.deepEqual(findJava(pathOf(first), [second]), { home: first });
});

test('a program that only leads to a Java names the real place', (t) => {
  const java = computer(t);
  const real = java('real', '21.0.1');
  const leading = java('leading', '21.0.1', { compiler: false, home: real });
  assert.deepEqual(findJava(pathOf(leading), []), { home: real });
});

test('a chosen Java is never replaced by another one', (t) => {
  const java = computer(t);
  const [old, good] = [java('old', '11.0.2'), java('good', '17.0.1')];
  const chosen = (home) => findJava({ ...pathOf(good), JAVA_HOME: home }, [good]);
  assert.match(chosen(old).problem, /old.* is Java 11\. JAVA_HOME leads there/);
  assert.match(chosen('/nowhere').problem, /no Java in \/nowhere\. JAVA_HOME leads there/);
  assert.deepEqual(chosen(good), { home: good });
  assert.match(findJava({ PATH: '' }, []).problem, /none was found/);
});
