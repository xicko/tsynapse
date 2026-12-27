import { t } from '@lingui/core/macro';
import type { AgentChange } from '@tsynapse/api';

import type { StepStatus } from './step';
import type { StepAction } from './step-actions';

export type Sentence = (about: string) => string;

export type Sentences = Readonly<Record<StepStatus, Sentence>>;

export const sentences: Readonly<Record<StepAction, Sentences>> = {
  run: {
    running: (command) => (command ? t`Running ${command}` : t`Running a command`),
    done: (command) => (command ? t`Ran ${command}` : t`Ran a command`),
    waiting: (command) => (command ? t`Wants to run ${command}` : t`Wants to run a command`),
    unknown: (command) => (command ? t`Started to run ${command}` : t`Started to run a command`),
    failed: (command) => (command ? t`Tried to run ${command}` : t`Tried to run a command`),
  },
  read: {
    running: (file) => (file ? t`Reading ${file}` : t`Reading a file`),
    done: (file) => (file ? t`Read ${file}` : t`Read a file`),
    waiting: (file) => (file ? t`Wants to read ${file}` : t`Wants to read a file`),
    unknown: (file) => (file ? t`Started to read ${file}` : t`Started to read a file`),
    failed: (file) => (file ? t`Tried to read ${file}` : t`Tried to read a file`),
  },
  edit: {
    running: (file) => (file ? t`Changing ${file}` : t`Changing a file`),
    done: (file) => (file ? t`Changed ${file}` : t`Changed a file`),
    waiting: (file) => (file ? t`Wants to change ${file}` : t`Wants to change a file`),
    unknown: (file) => (file ? t`Started to change ${file}` : t`Started to change a file`),
    failed: (file) => (file ? t`Tried to change ${file}` : t`Tried to change a file`),
  },
  search: {
    running: (words) => (words ? t`Searching for ${words}` : t`Searching`),
    done: (words) => (words ? t`Searched for ${words}` : t`Searched`),
    waiting: (words) => (words ? t`Wants to search for ${words}` : t`Wants to search`),
    unknown: (words) => (words ? t`Started to search for ${words}` : t`Started to search`),
    failed: (words) => (words ? t`Tried to search for ${words}` : t`Tried to search`),
  },
  fetch: {
    running: (page) => (page ? t`Opening ${page}` : t`Opening a page`),
    done: (page) => (page ? t`Opened ${page}` : t`Opened a page`),
    waiting: (page) => (page ? t`Wants to open ${page}` : t`Wants to open a page`),
    unknown: (page) => (page ? t`Started to open ${page}` : t`Started to open a page`),
    failed: (page) => (page ? t`Tried to open ${page}` : t`Tried to open a page`),
  },
  task: {
    running: (work) => (work ? t`A helper works: ${work}` : t`A helper works`),
    done: (work) => (work ? t`A helper finished: ${work}` : t`A helper finished`),
    waiting: (work) => (work ? t`Wants to start a helper: ${work}` : t`Wants to start a helper`),
    unknown: (work) => (work ? t`Started a helper: ${work}` : t`Started a helper`),
    failed: (work) => (work ? t`Tried it with a helper: ${work}` : t`Tried it with a helper`),
  },
  other: {
    running: (tool) => (tool ? t`Using ${tool}` : t`Using a tool`),
    done: (tool) => (tool ? t`Used ${tool}` : t`Used a tool`),
    waiting: (tool) => (tool ? t`Wants to use ${tool}` : t`Wants to use a tool`),
    unknown: (tool) => (tool ? t`Started to use ${tool}` : t`Started to use a tool`),
    failed: (tool) => (tool ? t`Tried to use ${tool}` : t`Tried to use a tool`),
  },
};

export const searchOfTheWeb: Sentences = {
  running: (words) => (words ? t`Searching the web for ${words}` : t`Searching the web`),
  done: (words) => (words ? t`Searched the web for ${words}` : t`Searched the web`),
  waiting: (words) =>
    words ? t`Wants to search the web for ${words}` : t`Wants to search the web`,
  unknown: (words) =>
    words ? t`Started to search the web for ${words}` : t`Started to search the web`,
  failed: (words) => (words ? t`Tried to search the web for ${words}` : t`Tried to search the web`),
};

export const changed: Readonly<Record<AgentChange['kind'], Sentence>> = {
  create: (file) => (file ? t`Created ${file}` : t`Created a file`),
  change: (file) => (file ? t`Changed ${file}` : t`Changed a file`),
  delete: (file) => (file ? t`Deleted ${file}` : t`Deleted a file`),
  move: (file) => (file ? t`Moved ${file}` : t`Moved a file`),
};
