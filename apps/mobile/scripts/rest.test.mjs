import assert from 'node:assert/strict';
import { test } from 'node:test';

import { readFrames, readFront, readThreads, readWakes, sharesBetween } from './rest/threads.mjs';

const thread = (id, name, user, system) =>
  `${id} (${name}) S 900 900 0 0 -1 1077952832 1 0 0 0 ${user} ${system} 0 0 10 -10 40 0 5`;

test('a share is what a thread worked of one core, and a new thread counts from nothing', () => {
  const before = readThreads(
    [thread(700, '.example.app', 100, 50), thread(701, 'mqt_v_js', 20, 0)].join('\r\n'),
    700,
  );
  const after = readThreads(
    [
      thread(700, '.example.app', 130, 80),
      thread(701, 'mqt_v_js', 26, 0),
      thread(702, 'RenderThread', 3, 0),
      thread(703, 'a (strange) name', 1, 2),
      'cat: /proc/700/task/704/stat: No such file or directory',
    ].join('\r\n'),
    700,
  );
  assert.deepEqual(sharesBetween(before, after, 30), {
    all: 2.4,
    main: 2,
    JavaScript: 0.2,
    drawing: 0.1,
    others: 0.1,
  });
});

test('reads how often a thread woke, what was drawn and which app is in front', () => {
  const status =
    'Name:\t.example.app\nvoluntary_ctxt_switches:\t4711\nnonvoluntary_ctxt_switches:\t9\n';
  assert.equal(readWakes(status), 4711);
  assert.equal(readFrames('Stats since: 1ns\nTotal frames rendered: 12\nJanky frames: 0\n'), 12);
  assert.equal(readFrames('No process found for: example'), undefined);
  for (const line of [
    '  topResumedActivity=ActivityRecord{1a2b u0 com.example.app/.MainActivity t12}',
    '    mResumedActivity: ActivityRecord{1a2b u0 com.example.app/com.example.Main t12}',
  ]) {
    assert.equal(readFront(`Display #0\n${line}\n`), 'com.example.app');
  }
  assert.equal(readFront('  topResumedActivity=null\n'), undefined);
});
