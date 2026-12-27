import type { Node } from '@tsynapse/api';
import { act, renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { HubSessionProvider } from '@/hub/hub-session';
import { openOnTab } from '@/navigation/places';
import { installFakeHub } from '@/testing/fake-hub';

import { rememberComputer } from './last-computer';
import { answerTerminals, createTerminal, desk, laptop } from './testing/open-terminals';
import { useNextTerminal } from './use-next-terminal';

jest.mock('@/navigation/places', () => ({ openOnTab: jest.fn() }));

const hub = installFakeHub();
const go = jest.mocked(openOnTab);
const terminal = (id: string | undefined) => ({ pathname: '/terminal', params: { id } });

function Session({ children }: { readonly children: ReactNode }) {
  return <HubSessionProvider hubUrl={hub.url}>{children}</HubSessionProvider>;
}

async function openWith(nodes: readonly Node[]) {
  answerTerminals(hub);
  hub.answer('get', '/nodes', { items: [...nodes] });
  hub.answer('post', '/terminals', createTerminal('new'));
  const { result } = renderHook(useNextTerminal, { wrapper: Session });
  await act(() => result.current());
}

const askedFor = () => hub.requests.find(({ method }) => method === 'POST')?.body;

beforeEach(() => go.mockReset());

test('the only computer is taken without a question, and is known from then on', async () => {
  await openWith([laptop]);
  expect(askedFor()).toMatchObject({ nodeId: laptop.id });
  expect(go.mock.calls).toEqual([[terminal('new')]]);
  hub.requests.length = 0;
  await openWith([desk, laptop]);
  expect(askedFor()).toMatchObject({ nodeId: laptop.id });
});

test('with several computers and none used before, the page asks', async () => {
  await openWith([desk, laptop]);
  expect(askedFor()).toBeUndefined();
  expect(go.mock.calls).toEqual([[terminal(undefined)]]);
});

test('another computer never takes the place of one that is off', async () => {
  rememberComputer(desk.id);
  await openWith([{ ...desk, connected: false }, laptop]);
  expect(askedFor()).toBeUndefined();
  expect(go.mock.calls).toEqual([[terminal(undefined)]]);
});
