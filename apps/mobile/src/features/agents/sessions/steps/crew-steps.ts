import { t } from '@lingui/core/macro';

import type { Sentences } from './step-sentences';

const toolOfTheProject = /^(?:mcp__tsynapse__|tsynapse\.)(\w+)$/;

const crewSentences: Readonly<Record<string, Sentences>> = {
  list_computers: {
    running: () => t`Looking at the computers`,
    done: () => t`Looked at the computers`,
    waiting: () => t`Wants to look at the computers`,
    unknown: () => t`Started to look at the computers`,
    failed: () => t`Tried to look at the computers`,
  },
  list_workers: {
    running: () => t`Looking at the workers`,
    done: () => t`Looked at the workers`,
    waiting: () => t`Wants to look at the workers`,
    unknown: () => t`Started to look at the workers`,
    failed: () => t`Tried to look at the workers`,
  },
  start_worker: {
    running: (worker) => (worker ? t`Starting the worker ${worker}` : t`Starting a worker`),
    done: (worker) => (worker ? t`Started the worker ${worker}` : t`Started a worker`),
    waiting: (worker) =>
      worker ? t`Wants to start the worker ${worker}` : t`Wants to start a worker`,
    unknown: (worker) =>
      worker ? t`Started to start the worker ${worker}` : t`Started to start a worker`,
    failed: (worker) =>
      worker ? t`Tried to start the worker ${worker}` : t`Tried to start a worker`,
  },
  message_worker: {
    running: (worker) => (worker ? t`Writing to ${worker}` : t`Writing to a worker`),
    done: (worker) => (worker ? t`Wrote to ${worker}` : t`Wrote to a worker`),
    waiting: (worker) => (worker ? t`Wants to write to ${worker}` : t`Wants to write to a worker`),
    unknown: (worker) =>
      worker ? t`Started to write to ${worker}` : t`Started to write to a worker`,
    failed: (worker) => (worker ? t`Tried to write to ${worker}` : t`Tried to write to a worker`),
  },
  read_worker: {
    running: (worker) => (worker ? t`Looking at ${worker}` : t`Looking at a worker`),
    done: (worker) => (worker ? t`Looked at ${worker}` : t`Looked at a worker`),
    waiting: (worker) => (worker ? t`Wants to look at ${worker}` : t`Wants to look at a worker`),
    unknown: (worker) =>
      worker ? t`Started to look at ${worker}` : t`Started to look at a worker`,
    failed: (worker) => (worker ? t`Tried to look at ${worker}` : t`Tried to look at a worker`),
  },
  wait_for_workers: {
    running: () => t`Waiting for the workers`,
    done: () => t`Waited for the workers`,
    waiting: () => t`Wants to wait for the workers`,
    unknown: () => t`Started to wait for the workers`,
    failed: () => t`Tried to wait for the workers`,
  },
  stop_worker: {
    running: (worker) => (worker ? t`Stopping ${worker}` : t`Stopping a worker`),
    done: (worker) => (worker ? t`Stopped ${worker}` : t`Stopped a worker`),
    waiting: (worker) => (worker ? t`Wants to stop ${worker}` : t`Wants to stop a worker`),
    unknown: (worker) => (worker ? t`Started to stop ${worker}` : t`Started to stop a worker`),
    failed: (worker) => (worker ? t`Tried to stop ${worker}` : t`Tried to stop a worker`),
  },
  message_manager: {
    running: () => t`Writing to the manager`,
    done: () => t`Wrote to the manager`,
    waiting: () => t`Wants to write to the manager`,
    unknown: () => t`Started to write to the manager`,
    failed: () => t`Tried to write to the manager`,
  },
  name_work: {
    running: (work) => (work ? t`Saying what it works on: ${work}` : t`Saying what it works on`),
    done: (work) => (work ? t`Said what it works on: ${work}` : t`Said what it works on`),
    waiting: (work) =>
      work ? t`Wants to say what it works on: ${work}` : t`Wants to say what it works on`,
    unknown: (work) =>
      work ? t`Started to say what it works on: ${work}` : t`Started to say what it works on`,
    failed: (work) =>
      work ? t`Tried to say what it works on: ${work}` : t`Tried to say what it works on`,
  },
  list_devices: {
    running: () => t`Looking at the devices`,
    done: () => t`Looked at the devices`,
    waiting: () => t`Wants to look at the devices`,
    unknown: () => t`Started to look at the devices`,
    failed: () => t`Tried to look at the devices`,
  },
  wake_device: {
    running: (device) => (device ? t`Waking ${device}` : t`Waking a device`),
    done: (device) => (device ? t`Woke ${device}` : t`Woke a device`),
    waiting: (device) => (device ? t`Wants to wake ${device}` : t`Wants to wake a device`),
    unknown: (device) => (device ? t`Started to wake ${device}` : t`Started to wake a device`),
    failed: (device) => (device ? t`Tried to wake ${device}` : t`Tried to wake a device`),
  },
  send_file: {
    running: (file) => (file ? t`Sending ${file}` : t`Sending a file`),
    done: (file) => (file ? t`Sent ${file}` : t`Sent a file`),
    waiting: (file) => (file ? t`Wants to send ${file}` : t`Wants to send a file`),
    unknown: (file) => (file ? t`Started to send ${file}` : t`Started to send a file`),
    failed: (file) => (file ? t`Tried to send ${file}` : t`Tried to send a file`),
  },
  run_command: {
    running: (command) =>
      command
        ? t`Running on another computer: ${command}`
        : t`Running a command on another computer`,
    done: (command) =>
      command ? t`Ran on another computer: ${command}` : t`Ran a command on another computer`,
    waiting: (command) =>
      command
        ? t`Wants to run on another computer: ${command}`
        : t`Wants to run a command on another computer`,
    unknown: (command) =>
      command
        ? t`Started to run on another computer: ${command}`
        : t`Started to run a command on another computer`,
    failed: (command) =>
      command
        ? t`Tried to run on another computer: ${command}`
        : t`Tried to run a command on another computer`,
  },
  mock_location: {
    running: (device) =>
      device ? t`Setting a mock location on ${device}` : t`Setting a mock location`,
    done: (device) => (device ? t`Set a mock location on ${device}` : t`Set a mock location`),
    waiting: (device) =>
      device ? t`Wants to set a mock location on ${device}` : t`Wants to set a mock location`,
    unknown: (device) =>
      device ? t`Started to set a mock location on ${device}` : t`Started to set a mock location`,
    failed: (device) =>
      device ? t`Tried to set a mock location on ${device}` : t`Tried to set a mock location`,
  },
  change_mock_location: {
    running: (device) =>
      device ? t`Changing the mock location of ${device}` : t`Changing a mock location`,
    done: (device) =>
      device ? t`Changed the mock location of ${device}` : t`Changed a mock location`,
    waiting: (device) =>
      device
        ? t`Wants to change the mock location of ${device}`
        : t`Wants to change a mock location`,
    unknown: (device) =>
      device
        ? t`Started to change the mock location of ${device}`
        : t`Started to change a mock location`,
    failed: (device) =>
      device
        ? t`Tried to change the mock location of ${device}`
        : t`Tried to change a mock location`,
  },
  propose_rule: {
    running: (rule) => (rule ? t`Suggesting a rule about ${rule}` : t`Suggesting a rule`),
    done: (rule) => (rule ? t`Suggested a rule about ${rule}` : t`Suggested a rule`),
    waiting: (rule) =>
      rule ? t`Wants to suggest a rule about ${rule}` : t`Wants to suggest a rule`,
    unknown: (rule) =>
      rule ? t`Started to suggest a rule about ${rule}` : t`Started to suggest a rule`,
    failed: (rule) =>
      rule ? t`Tried to suggest a rule about ${rule}` : t`Tried to suggest a rule`,
  },
  leave_for_owner: {
    running: (entry) => (entry ? t`Leaving for you: ${entry}` : t`Leaving something for you`),
    done: (entry) => (entry ? t`Left for you: ${entry}` : t`Left something for you`),
    waiting: (entry) =>
      entry ? t`Wants to leave for you: ${entry}` : t`Wants to leave something for you`,
    unknown: (entry) =>
      entry ? t`Started to leave for you: ${entry}` : t`Started to leave something for you`,
    failed: (entry) =>
      entry ? t`Tried to leave for you: ${entry}` : t`Tried to leave something for you`,
  },
  list_left_for_owner: {
    running: () => t`Looking at what is left for you`,
    done: () => t`Looked at what is left for you`,
    waiting: () => t`Wants to look at what is left for you`,
    unknown: () => t`Started to look at what is left for you`,
    failed: () => t`Tried to look at what is left for you`,
  },
  replace_left_for_owner: {
    running: (entry) =>
      entry ? t`Tidying what is left for you: ${entry}` : t`Tidying what is left for you`,
    done: (entry) =>
      entry ? t`Tidied what is left for you: ${entry}` : t`Tidied what is left for you`,
    waiting: (entry) =>
      entry
        ? t`Wants to tidy what is left for you: ${entry}`
        : t`Wants to tidy what is left for you`,
    unknown: (entry) =>
      entry
        ? t`Started to tidy what is left for you: ${entry}`
        : t`Started to tidy what is left for you`,
    failed: (entry) =>
      entry
        ? t`Tried to tidy what is left for you: ${entry}`
        : t`Tried to tidy what is left for you`,
  },
  read_notifications: {
    running: (device) =>
      device ? t`Reading notifications of ${device}` : t`Reading notifications`,
    done: (device) => (device ? t`Read notifications of ${device}` : t`Read notifications`),
    waiting: (device) =>
      device ? t`Wants to read notifications of ${device}` : t`Wants to read notifications`,
    unknown: (device) =>
      device ? t`Started to read notifications of ${device}` : t`Started to read notifications`,
    failed: (device) =>
      device ? t`Tried to read notifications of ${device}` : t`Tried to read notifications`,
  },
};

const waitsInTheHub = /The start waits in the hub/;

export function waitsForOwner(tool: string, answer: string): boolean {
  return toolOfTheProject.exec(tool)?.[1] === 'start_worker' && waitsInTheHub.test(answer);
}

export function crewSentencesOf(tool: string): Sentences | undefined {
  const name = toolOfTheProject.exec(tool)?.[1] ?? '';
  return Object.hasOwn(crewSentences, name) ? crewSentences[name] : undefined;
}
