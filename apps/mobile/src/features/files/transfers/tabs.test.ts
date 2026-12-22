import { installFakeHub } from '@/testing/fake-hub';

import { chosenFrom, dropUnknownSources } from '../on-device/sources.web';
import { browserFile } from '../testing/browser-file';
import { contentOf } from '../testing/content';
import { phaseOf, settle, startEngine, stopEngines, until } from '../testing/engine-harness';
import { FakeChannel } from '../testing/fake-channel';
import { FakeFiles } from '../testing/fake-files';
import { savedTransfers } from './saved-transfers';
import type { TransferEngine } from './transfer-engine';

jest.mock('../on-device/downloads', () => jest.requireActual<object>('../on-device/downloads.web'));
jest.mock('../on-device/sources', () => jest.requireActual<object>('../on-device/sources.web'));
jest.mock('../on-device/tab-claims', () =>
  jest.requireActual<object>('../on-device/tab-claims.web'),
);

const hub = installFakeHub();
const content = contentOf(50_000);
const timeToAsk = 1_000;
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  Object.assign(globalThis, { BroadcastChannel: FakeChannel });
  files = new FakeFiles(hub);
  files.uploadLimit = 10_000;
});

afterEach(() => {
  stopEngines();
  jest.useRealTimers();
});

const openTab = () => startEngine(hub);
const phasesOf = (...tabs: readonly { readonly engine: TransferEngine }[]) =>
  tabs.map(({ engine }) => phaseOf(engine));

async function uploadInOneTab() {
  files.beforeAppend = () => new Promise(() => undefined);
  const tab = openTab();
  await tab.engine.upload(chosenFrom(browserFile('holiday.mp4', content)));
  await until(() => files.chunks.length === 1);
  return tab;
}

function closeTab({ engine }: { readonly engine: TransferEngine }) {
  engine.stop();
  dropUnknownSources(new Set());
}

test('an upload of an open tab does not show in another one', async () => {
  const first = await uploadInOneTab();
  const second = openTab();
  await settle(timeToAsk);
  second.engine.wake();
  await settle(timeToAsk);
  expect(phasesOf(first, second)).toEqual(['moving', 'none']);
  expect(files.uploads.size).toBe(1);
});

test('an upload of a closed tab can be continued in another one', async () => {
  const first = await uploadInOneTab();
  const second = openTab();
  await settle(timeToAsk);
  closeTab(first);
  second.engine.wake();
  await until(() => phaseOf(second.engine) === 'needs-file');
});

test.each([0, 1, 100, 299, 301])(
  'of two tabs that open %d ms apart, one takes the upload',
  async (gap) => {
    for (let round = 0; round < 6; round += 1) {
      closeTab(await uploadInOneTab());
      const tabs = [openTab()];
      await settle(gap);
      tabs.push(openTab());
      await settle(timeToAsk);
      expect(phasesOf(...tabs).sort()).toEqual(['needs-file', 'none']);
      for (const { engine } of tabs) {
        const [transfer] = engine.store.getState().transfers;
        if (transfer) await engine.cancel(transfer.record.id);
      }
      tabs.forEach(closeTab);
      expect(savedTransfers()).toEqual([]);
      files.chunks.length = 0;
    }
  },
);

test('an upload that starts while another tab looks around stays where it is', async () => {
  closeTab(await uploadInOneTab());
  const second = openTab();
  await settle(100);
  const third = openTab();
  await third.engine.upload(chosenFrom(browserFile('new.mp4', contentOf(100))));
  await settle(timeToAsk);
  const names = [second, third].map(({ engine }) =>
    engine.store.getState().transfers.map(({ record }) => record.name),
  );
  expect(names.flat().sort()).toEqual(['holiday.mp4', 'new.mp4']);
  expect(names[1]).toContain('new.mp4');
});
