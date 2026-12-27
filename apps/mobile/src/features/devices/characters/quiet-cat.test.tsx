import { act, screen } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import { useReducedMotion } from 'react-native-reanimated';

import { PageErrorBoundary } from '@/components/app-error-boundary';
import { EmptyPage } from '@/components/empty-page';
import { PartsOfPage, usePageParts } from '@/queries/missing-parts';
import { renderInApp } from '@/testing/render-in-app';

import { quietScenes } from './quiet-scenes';
import { Sprite } from './sprite';
import { beat } from './sprite-sheet';

jest.mock('./sprite', () => ({ Sprite: jest.fn(() => null) }));
jest.mock('react-native-reanimated', () => {
  const actual = jest.requireActual<object>('react-native-reanimated');
  return Object.create(actual, { useReducedMotion: { value: jest.fn(() => false) } }) as object;
});

const drawing = jest.mocked(Sprite);
const asleep = 8;

beforeEach(() => {
  jest.useFakeTimers();
  drawing.mockReset().mockReturnValue(<></>);
  jest.mocked(useReducedMotion).mockReturnValue(false);
});
afterEach(() => {
  jest.restoreAllMocks();
  jest.useRealTimers();
});

function Page({ children }: { readonly children: ReactNode }) {
  return <PartsOfPage value={usePageParts()}>{children}</PartsOfPage>;
}

const cats = () => screen.queryAllByTestId(/^quiet cat/, { includeHiddenElements: true });
const cell = () => drawing.mock.lastCall?.[0].cells[0];
const messages = <EmptyPage key="messages" title="No messages yet" message="Write one." />;
const files = <EmptyPage key="files" title="No files yet" message="Send one." />;

test('a page has one cat, also with two empty places, and none is outside of a page', () => {
  const { rerender } = renderInApp(
    <Page>
      {messages}
      {files}
    </Page>,
  );
  expect(cats()).toHaveLength(1);
  rerender(<Page>{files}</Page>);
  expect(screen.getByText('No files yet')).toBeOnTheScreen();
  expect(cats()).toHaveLength(1);
  rerender(files);
  expect(screen.getByText('No files yet')).toBeOnTheScreen();
  expect(cats()).toHaveLength(0);
});

test('a search without a result has no cat', () => {
  renderInApp(
    <Page>
      <EmptyPage title="No file found" message="Try another name." isPlain />
    </Page>,
  );
  expect(screen.getByText('No file found')).toBeOnTheScreen();
  expect(cats()).toHaveLength(0);
});

test('it falls asleep, and then nothing is drawn any more', () => {
  renderInApp(<Page>{messages}</Page>);
  expect(cell()).toBe(quietScenes.fallsAsleep[0]?.cell);
  for (const { beats } of quietScenes.fallsAsleep) {
    act(() => jest.advanceTimersByTime(beats * beat));
  }
  expect(cell()).toBe(asleep);
  const drawn = drawing.mock.calls.length;
  act(() => jest.advanceTimersByTime(60_000));
  expect(drawing.mock.calls).toHaveLength(drawn);
});

test('with less movement it is asleep from the start', () => {
  jest.mocked(useReducedMotion).mockReturnValue(true);
  renderInApp(<Page>{messages}</Page>);
  act(() => jest.advanceTimersByTime(10_000));
  expect(new Set(drawing.mock.calls.map(([{ cells }]) => cells[0]))).toEqual(new Set([asleep]));
});

test('a page that stopped working keeps its words when the drawing fails too', () => {
  jest.spyOn(console, 'error').mockImplementation(() => undefined);
  drawing.mockImplementation(() => {
    throw new Error('no drawing');
  });
  renderInApp(<PageErrorBoundary error={new Error('broken')} retry={() => Promise.resolve()} />);
  expect(drawing).toHaveBeenCalled();
  expect(cats()).toHaveLength(0);
  expect(screen.getByText('This page stopped working')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Retry' })).toBeOnTheScreen();
});
