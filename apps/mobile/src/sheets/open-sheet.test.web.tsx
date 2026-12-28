import { BottomSheet } from '@tsynapse/ui';
import { getSheetStack, lateSheet, SheetHost, ToastsAboveSheets } from '@tsynapse/ui/sheets';

import { closeSheets } from '@/navigation/close-sheets';
import { tellMissing } from '@/page/tell-missing';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { createGate } from '@/testing/gate';
import { until } from '@/testing/turns';

import { openSheet } from './open-sheet';

jest.mock('@/page/tell-missing', () => ({ tellMissing: jest.fn(() => Promise.resolve()) }));

const NameSheet = () => (
  <BottomSheet id="device-name-sheet" title="Rename">
    {null}
  </BottomSheet>
);
const RuleSheet = () => (
  <BottomSheet id="rule-sheet" title="Rule">
    {null}
  </BottomSheet>
);
const openSheets = () => getSheetStack().map(({ id }) => id);
const text = () => document.body.textContent;

let gate = createGate();
let remove: () => Promise<void>;
const load = jest.fn(() => gate.pass().then(() => NameSheet));

beforeEach(async () => {
  gate = createGate();
  load.mockClear();
  jest.mocked(tellMissing).mockClear();
  window.history.replaceState(null, '', '/devices');
  const sheets = {
    'device-name-sheet': lateSheet(load),
    'rule-sheet': lateSheet(() => Promise.resolve(RuleSheet)),
  };
  remove = await drawInBrowser(
    <>
      <SheetHost sheets={sheets} />
      <ToastsAboveSheets />
    </>,
  );
});

afterEach(async () => {
  await doing(() => void closeSheets());
  await remove();
});

const open = () => doing(() => void openSheet('device-name-sheet', { deviceId: 'n1' }));

test('a sheet that comes late says so, and opens when it is here', async () => {
  await open();
  expect(openSheets()).toEqual([]);
  await until(() => text().includes('Loading…'), 'It does not say that it loads');
  gate.open();
  await until(() => openSheets().includes('device-name-sheet'), 'The sheet did not open');
  await until(() => text().includes('Rename'), 'The sheet is empty');
});

test('only the sheet that was asked for last opens', async () => {
  await open();
  await doing(() => void openSheet('rule-sheet'));
  await until(() => openSheets().includes('rule-sheet'), 'The second sheet did not open');
  await doing(() => gate.open());
  expect(openSheets()).toEqual(['rule-sheet']);
});

test('a sheet does not open on another page', async () => {
  await open();
  window.history.replaceState(null, '', '/agents');
  await doing(() => gate.open());
  expect(openSheets()).toEqual([]);
});

test('a sheet that cannot load says why, and the next try loads it again', async () => {
  load.mockRejectedValueOnce(new Error('Loading module /_expo/a.js failed.'));
  await open();
  expect(tellMissing).toHaveBeenCalledTimes(1);
  expect(openSheets()).toEqual([]);
  gate.open();
  await open();
  await until(() => openSheets().includes('device-name-sheet'), 'The sheet did not open');
});
