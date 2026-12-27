export type Verb = readonly [now: string, done: string, plain: string];

type CrewStep = { readonly verb: Verb; readonly whom: string; readonly named?: string };

const toolOfTheProject = /^(?:mcp__tsynapse__|tsynapse\.)(\w+)$/;
const looks: Verb = ['Looking at', 'Looked at', 'look at'];
const writes: Verb = ['Writing to', 'Wrote to', 'write to'];

const crewSteps: Readonly<Record<string, CrewStep>> = {
  list_computers: { verb: looks, whom: 'the computers' },
  list_workers: { verb: looks, whom: 'the workers' },
  start_worker: { verb: ['Starting', 'Started', 'start'], whom: 'a worker', named: 'the worker' },
  message_worker: { verb: writes, whom: 'a worker' },
  read_worker: { verb: looks, whom: 'a worker' },
  wait_for_workers: { verb: ['Waiting for', 'Waited for', 'wait for'], whom: 'the workers' },
  stop_worker: { verb: ['Stopping', 'Stopped', 'stop'], whom: 'a worker' },
  message_manager: { verb: writes, whom: 'the manager' },
  name_work: {
    verb: ['Saying', 'Said', 'say'],
    whom: 'what it works on',
    named: 'what it works on:',
  },
  list_devices: { verb: looks, whom: 'the devices' },
  wake_device: { verb: ['Waking', 'Woke', 'wake'], whom: 'a device' },
  send_file: { verb: ['Sending', 'Sent', 'send'], whom: 'a file' },
  run_command: {
    verb: ['Running', 'Ran', 'run'],
    whom: 'a command on another computer',
    named: 'on another computer:',
  },
  propose_rule: {
    verb: ['Suggesting', 'Suggested', 'suggest'],
    whom: 'a rule',
    named: 'a rule about',
  },
  leave_for_owner: {
    verb: ['Leaving', 'Left', 'leave'],
    whom: 'something for you',
    named: 'for you:',
  },
  list_left_for_owner: { verb: looks, whom: 'what is left for you' },
  replace_left_for_owner: {
    verb: ['Tidying', 'Tidied', 'tidy'],
    whom: 'what is left for you',
    named: 'what is left for you:',
  },
  read_notifications: {
    verb: ['Reading', 'Read', 'read'],
    whom: 'notifications',
    named: 'notifications of',
  },
};

export function crewStepOf(tool: string): CrewStep | undefined {
  const name = toolOfTheProject.exec(tool)?.[1] ?? '';
  return Object.hasOwn(crewSteps, name) ? crewSteps[name] : undefined;
}

export function whomOf({ whom, named }: CrewStep, about: string): string {
  return about ? [named, about].filter(Boolean).join(' ') : whom;
}
