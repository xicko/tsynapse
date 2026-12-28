import { createRule } from '@/testing/rule-fixture';

import { actionsOf, checkDraft, draftOf, newDraft } from './rule-draft';
import { asName, inOneSentence, sentenceOf, whatIsGone } from './rule-words';

const whole = {
  ...newDraft(),
  deviceId: 'phone',
  does: ['wake', 'message'],
  computers: ['desk'],
  text: ' Hello ',
} as const;

test('a rule becomes a draft and the same rule again', () => {
  const rule = createRule({
    actions: [
      { kind: 'wake', deviceId: 'desk', targetName: 'desk' },
      { kind: 'run-job', jobId: 'report', targetName: 'Report' },
      { kind: 'message', text: 'Hello', targetName: 'Hello' },
    ],
  });
  expect(checkDraft(draftOf(rule), '')).toEqual({
    body: {
      name: 'Arrive',
      trigger: { kind: 'home', deviceId: 'phone' },
      actions: [
        { kind: 'wake', deviceId: 'desk' },
        { kind: 'run-job', jobId: 'report' },
        { kind: 'message', text: 'Hello' },
      ],
      mostPerHour: 6,
    },
  });
});

test('a rule that lost a computer, a job or its phone can be edited', () => {
  const { triggerName: _, ...rule } = createRule({
    actions: [
      { kind: 'wake', deviceId: 'desk', targetName: 'desk' },
      { kind: 'wake', deviceId: 'sold' },
      { kind: 'run-job', jobId: 'deleted' },
    ],
  });
  const draft = draftOf(rule);
  expect(checkDraft(draft, '')).toEqual({
    problems: { 'trigger.deviceId': 'Choose a device.', jobs: 'Choose a job.' },
  });
  expect(checkDraft({ ...draft, deviceId: 'phone', jobs: ['report'] }, '')).toMatchObject({
    body: {
      trigger: { kind: 'home', deviceId: 'phone' },
      actions: [
        { kind: 'wake', deviceId: 'desk' },
        { kind: 'run-job', jobId: 'report' },
      ],
    },
  });
});

test('a rule for a message keeps its app, its words and the phone that rings', () => {
  const rule = createRule({
    trigger: { kind: 'message', appId: 'com.example.chat', words: 'urgent' },
    triggerName: 'Chat',
    actions: [
      { kind: 'wake', deviceId: 'desk', targetName: 'desk' },
      { kind: 'ring', deviceId: 'phone', targetName: 'phone' },
    ],
  });
  const draft = draftOf(rule);
  expect(checkDraft(draft, '')).toMatchObject({
    body: {
      trigger: { kind: 'message', appId: 'com.example.chat', words: 'urgent' },
      actions: [
        { kind: 'wake', deviceId: 'desk' },
        { kind: 'ring', deviceId: 'phone' },
      ],
    },
  });
  expect(sentenceOf(rule)).toBe(
    'When a message of Chat with “urgent” comes, wake desk and ring phone',
  );
  expect(checkDraft({ ...draft, onlyApp: false }, '')).toMatchObject({
    body: { trigger: { kind: 'message', words: 'urgent' } },
  });
  expect(checkDraft({ ...draft, onlyApp: false, words: ' ', phones: [] }, '')).toEqual({
    problems: { 'trigger.words': 'Enter a word.', phones: 'Choose a phone.' },
  });
});

test('a rule for every app is not one that lost its app', () => {
  const { triggerName: _, ...rule } = createRule({ trigger: { kind: 'message', words: 'urgent' } });
  expect(sentenceOf(rule)).toBe('When a message with “urgent” comes, wake desk');
  expect(whatIsGone(rule)).toBeUndefined();
});

test('a rule for a problem or for the end of a job stays what it is', () => {
  const full = createRule({
    trigger: { kind: 'problem', problem: 'computer-disk' },
    triggerName: 'The disk of a computer is full',
  });
  expect(sentenceOf(full)).toBe('When the disk of a computer is full, wake desk');
  expect(checkDraft(draftOf(full), '')).toMatchObject({ body: { trigger: full.trigger } });
  const failed = createRule({
    trigger: { kind: 'job-failed', jobId: 'copy' },
    triggerName: 'Nightly copy',
  });
  expect(sentenceOf(failed)).toBe('When Nightly copy fails, wake desk');
  expect(checkDraft(draftOf(failed), '')).toMatchObject({ body: { trigger: failed.trigger } });
  expect(checkDraft({ ...draftOf(failed), endedJob: undefined }, '')).toEqual({
    problems: { 'trigger.jobId': 'Choose a job.' },
  });
});

test('a rule for agents takes one computer or every one', () => {
  const rule = createRule({
    trigger: { kind: 'agent-done', deviceId: 'desk' },
    triggerName: 'desk',
  });
  expect(sentenceOf(rule)).toBe('When an agent on desk is done, wake desk');
  expect(checkDraft(draftOf(rule), '')).toMatchObject({ body: { trigger: rule.trigger } });
  expect(checkDraft({ ...draftOf(rule), deviceId: undefined }, '')).toMatchObject({
    body: { trigger: { kind: 'agent-done' } },
  });
});

test('a rule for a tag needs one', () => {
  const rule = createRule({ trigger: { kind: 'tag', tagId: 'door' }, triggerName: 'Door' });
  expect(sentenceOf(rule)).toBe('When Door is tapped, wake desk');
  expect(checkDraft(draftOf(rule), '')).toMatchObject({ body: { trigger: rule.trigger } });
  expect(checkDraft({ ...draftOf(rule), tag: undefined }, '')).toEqual({
    problems: { 'trigger.tagId': 'Choose a tag.' },
  });
  const { triggerName: _, ...ofLostTag } = rule;
  expect(whatIsGone(ofLostTag)).toBe('The tag that starts it was deleted');
});

test('a rule for every problem lost nothing, one for a deleted job did', () => {
  const { triggerName: _, ...rule } = createRule({ trigger: { kind: 'problem' } });
  expect(sentenceOf(rule)).toBe('When there is a problem, wake desk');
  expect(whatIsGone(rule)).toBeUndefined();
  const ofJob = { ...rule, trigger: { kind: 'job-done', jobId: 'copy' } } as const;
  expect(sentenceOf(ofJob)).toBe('When a deleted job is done, wake desk');
  expect(whatIsGone(ofJob)).toBe('The job that starts it was deleted');
});

test('a rule pauses all agents or lets them go on, never both', () => {
  const rule = createRule({
    actions: [
      { kind: 'pause-agents', targetName: 'all agents' },
      { kind: 'message', text: 'Hello', targetName: 'Hello' },
    ],
  });
  expect(sentenceOf(rule)).toBe('When phone comes home, pause all agents and send “Hello”');
  const draft = draftOf(rule);
  expect(checkDraft(draft, '')).toMatchObject({
    body: { actions: [{ kind: 'pause-agents' }, { kind: 'message', text: 'Hello' }] },
  });
  expect(checkDraft({ ...draft, does: ['pause-agents', 'resume-agents'] }, '')).toEqual({
    problems: { actions: 'Pause the agents or let them continue, not both.' },
  });
});

test('what is no longer chosen is not done', () => {
  expect(actionsOf({ ...whole, does: ['message'] })).toEqual([{ kind: 'message', text: 'Hello' }]);
});

test('a draft says what is missing', () => {
  expect(checkDraft(newDraft(), '')).toEqual({
    problems: { 'trigger.deviceId': 'Choose a device.', actions: 'Choose what it does.' },
  });
  expect(
    checkDraft(
      { ...whole, does: ['wake', 'run-job', 'message'], computers: [], text: ' ', perHour: 61 },
      '',
    ),
  ).toEqual({
    problems: {
      computers: 'Choose a computer.',
      jobs: 'Choose a job.',
      text: 'Enter a message.',
      mostPerHour: 'Enter a number from 1 to 60.',
    },
  });
  expect(checkDraft({ ...whole, computers: ['a', 'b', 'c'] }, '')).toEqual({
    problems: { actions: 'At most 3 things at once.' },
  });
});

test('a rule without a name is named after what it does', () => {
  expect(checkDraft(whole, 'When phone comes home, wake desk')).toMatchObject({
    body: { name: 'When phone comes home, wake desk' },
  });
  expect(asName('long '.repeat(40))).toHaveLength(100);
});

test('a rule that is named after what it does gets a new name with a new deed', () => {
  const rule = createRule({ name: sentenceOf(createRule()) });
  expect(draftOf(rule).name).toBe('');
  expect(draftOf({ ...rule, name: 'Arrive' }).name).toBe('Arrive');
});

test('a sentence says what a rule does, also when a part is gone or newer than the app', () => {
  expect(inOneSentence('phone comes home', ['wake desk', 'run Report', 'send “Hi”'])).toBe(
    'When phone comes home, wake desk, run Report and send “Hi”',
  );
  const { triggerName: _, ...withoutPhone } = createRule();
  expect(sentenceOf(withoutPhone)).toBe('When a removed device comes home, wake desk');
  expect(whatIsGone(withoutPhone)).toBe('The device that starts it was removed');
  const withoutDesk = createRule({ actions: [{ kind: 'wake', deviceId: 'desk' }] });
  expect(sentenceOf(withoutDesk)).toBe('When phone comes home, wake a removed computer');
  expect(whatIsGone(withoutDesk)).toBe('Something that it needs no longer exists');
  const newer = createRule({
    trigger: { kind: 'full-moon' as 'home' },
    actions: [{ kind: 'dance' as 'wake', targetName: 'desk' }],
  });
  expect(sentenceOf(newer)).toBe(
    'When something happens that only a newer app can show, do something that only a newer app can show',
  );
});

test('a rule sends a page to two computers and stays what it is', () => {
  const url = 'https://example.com/board';
  const rule = createRule({
    actions: [
      { kind: 'send-page', deviceId: 'desk', url, targetName: 'example.com/board to desk' },
      { kind: 'send-page', deviceId: 'attic', url, targetName: 'example.com/board to attic' },
    ],
  });
  const draft = draftOf(rule);
  expect(sentenceOf(rule)).toBe(
    'When phone comes home, send example.com/board to desk and send example.com/board to attic',
  );
  expect(actionsOf(draft)).toEqual([
    { kind: 'send-page', deviceId: 'desk', url },
    { kind: 'send-page', deviceId: 'attic', url },
  ]);
  expect(checkDraft({ ...draft, page: 'example.com', screens: [] }, '')).toEqual({
    problems: {
      page: 'Enter an address that begins with https://.',
      screens: 'Choose a computer.',
    },
  });
});

test('a rule keeps the task of its agent apart from its message', () => {
  const rule = createRule({
    actions: [
      { kind: 'start-agent', task: 'Look', deviceId: 'desk', targetName: 'on desk “Look”' },
      { kind: 'message', text: 'It is full', targetName: 'It is full' },
    ],
  });
  const draft = draftOf(rule);
  expect(sentenceOf(rule)).toBe(
    'When phone comes home, ask an agent on desk “Look” and send “It is full”',
  );
  expect(actionsOf(draft)).toEqual([
    { kind: 'start-agent', task: 'Look', deviceId: 'desk' },
    { kind: 'message', text: 'It is full' },
  ]);
  expect(actionsOf({ ...draft, agentOn: undefined, does: ['start-agent'] })).toEqual([
    { kind: 'start-agent', task: 'Look' },
  ]);
  expect(checkDraft({ ...draft, task: ' ' }, '')).toEqual({
    problems: { task: 'Enter what it should do.' },
  });
});

test('the page and the task stay when their computer is gone', () => {
  const { page, screens, task, agentOn } = draftOf(
    createRule({
      actions: [
        { kind: 'send-page', deviceId: 'gone', url: 'https://example.com' },
        { kind: 'start-agent', deviceId: 'gone', task: 'Look what fills it' },
      ],
    }),
  );
  expect({ page, screens, task, agentOn }).toEqual({
    page: 'https://example.com',
    screens: [],
    task: 'Look what fills it',
    agentOn: undefined,
  });
});
