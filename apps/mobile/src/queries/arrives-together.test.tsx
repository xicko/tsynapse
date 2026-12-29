import { act, screen } from '@testing-library/react-native';
import type { ReactElement } from 'react';
import { Text } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useProblems } from '@/features/problems/problems-queries';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { ArrivesTogether, useCameLate } from './arrives-together';
import { AwaitedAbove, AwaitedParts, useWhatIsAwaited } from './awaited-parts';
import { useTellMissing } from './missing-parts';

const hub = installFakeHub();
const takesLong = 'This takes longer than usual.';
const loading = 'Loading the page…';

function Above() {
  const nodes = useNodes();
  useTellMissing(nodes, 'computers');
  const cameLate = useCameLate(nodes.data !== undefined);
  if (!nodes.data) return null;
  return <Text>{cameLate ? 'One line' : 'All computers'}</Text>;
}

function Alone() {
  useProblems();
  return <Text>Nobody waits for me</Text>;
}

const show = (content: ReactElement) =>
  renderWithHub(hub, <ArrivesTogether loading={loading}>{content}</ArrivesTogether>);

const step = 50;
const pass = async (time: number) => {
  for (let passed = 0; passed < time; passed += step) {
    await act(() => jest.advanceTimersByTimeAsync(step));
  }
};

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('waits for a part that is on its way, and then shows all of it at once', async () => {
  const gate = createGate();
  hub.answer('get', '/nodes', async () => {
    await gate.pass();
    return { items: [] };
  });
  show(<Above />);
  await pass(200);
  expect(screen.getByText(loading)).toBeOnTheScreen();
  gate.open();
  await pass(100);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('All computers')).toBeOnTheScreen();
});

test('a page that was known before waits for its parts too', async () => {
  const gate = createGate();
  hub.answer('get', '/nodes', async () => {
    await gate.pass();
    return { items: [] };
  });
  renderWithHub(
    hub,
    <ArrivesTogether still loading={loading}>
      <Above />
    </ArrivesTogether>,
  );
  await pass(200);
  expect(screen.getByText(loading)).toBeOnTheScreen();
  gate.open();
  await pass(100);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('All computers')).toBeOnTheScreen();
});

test('a page that was known before and has all of its parts is there at once', () => {
  renderWithHub(
    hub,
    <ArrivesTogether still loading={loading}>
      <Text>Everything</Text>
    </ArrivesTogether>,
  );
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('Everything')).toBeOnTheScreen();
});

function UnderALine() {
  const awaited = useWhatIsAwaited();
  return (
    <>
      <AwaitedParts value={awaited}>
        <Above />
      </AwaitedParts>
      <AwaitedAbove value={awaited}>
        <ArrivesTogether loading={loading}>
          <Text>The page</Text>
        </ArrivesTogether>
      </AwaitedAbove>
    </>
  );
}

test('waits for the line above the page, but not for long', async () => {
  const gate = createGate();
  hub.answer('get', '/nodes', async () => {
    await gate.pass();
    return { items: [] };
  });
  const { unmount } = renderWithHub(hub, <UnderALine />);
  await pass(200);
  expect(screen.getByText(loading)).toBeOnTheScreen();
  gate.open();
  await pass(100);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  unmount();

  hub.answer('get', '/nodes', async () => {
    await createGate().pass();
    return { items: [] };
  });
  renderWithHub(hub, <UnderALine />);
  await pass(450);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('The page')).toBeOnTheScreen();
});

test('does not wait longer than a moment, and a late part knows that it is late', async () => {
  const gate = createGate();
  hub.answer('get', '/nodes', async () => {
    await gate.pass();
    return { items: [] };
  });
  show(<Above />);
  await pass(450);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  gate.open();
  await pass(100);
  expect(screen.getByText('One line')).toBeOnTheScreen();
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
});

test('takes no part any more in its last moment, so that nothing opens in sight', async () => {
  const gate = createGate();
  hub.answer('get', '/nodes', async () => {
    await gate.pass();
    return { items: [] };
  });
  show(<Above />);
  await pass(350);
  expect(screen.getByText(loading)).toBeOnTheScreen();
  gate.open();
  await pass(100);
  expect(screen.getByText('One line')).toBeOnTheScreen();
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
});

test('does not wait for what no part asked it to wait for', async () => {
  hub.answer('get', '/problems', () =>
    createGate()
      .pass()
      .then(() => ({ items: [], kinds: [] })),
  );
  show(<Alone />);
  await pass(10);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('Nobody waits for me')).toBeOnTheScreen();
});

test('says after eight seconds that it takes long, and not before', async () => {
  const late = () => screen.queryByText(takesLong);
  renderWithHub(hub, <ArrivesTogether loading={loading}>{undefined}</ArrivesTogether>);
  await pass(7_500);
  expect(late()).not.toBeOnTheScreen();
  await pass(1_000);
  expect(late()).toBeOnTheScreen();
  expect(screen.getByText(loading)).toBeOnTheScreen();
});

test('draws the shape of the page while it waits, and words once it takes long', async () => {
  const shape = <Text testID="shape">.</Text>;
  const drawn = () => screen.queryByTestId('shape', { includeHiddenElements: true });
  renderWithHub(
    hub,
    <ArrivesTogether loading={loading} shape={shape}>
      {undefined}
    </ArrivesTogether>,
  );
  expect(drawn()).toBeOnTheScreen();
  expect(screen.getByLabelText(loading)).toBeBusy();
  await pass(8_500);
  expect(drawn()).not.toBeOnTheScreen();
  expect(screen.getByText(takesLong)).toBeOnTheScreen();
});
