import { act, renderHook, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { HubSessionProvider } from '@/hub/hub-session';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { keptCommands, useCommands } from './commands';

const hub = installFakeHub();
const commandsPath = '/devices/{deviceId}/adb/commands';

function Session({ children }: { readonly children: ReactNode }) {
  return <HubSessionProvider hubUrl={hub.url}>{children}</HubSessionProvider>;
}

function useBoth() {
  return { phone: useCommands('phone'), tablet: useCommands('tablet') };
}

const textsOf = ({ runs }: ReturnType<typeof useCommands>) => runs.map(({ text }) => text);

test('only the last commands are kept, over all devices, and none that still runs', async () => {
  const { result } = renderHook(useBoth, { wrapper: Session });
  const slow = createGate();
  hub.answer('post', commandsPath, async () => {
    await slow.pass();
    throw new Error('this command never ends');
  });
  act(() => result.current.tablet.run('slow', ['slow']));
  await waitFor(() => expect(slow.wasReached()).toBe(true));

  hub.answer('post', commandsPath, { nodeId: 'desk', exitCode: 0, output: '', truncated: false });
  const ran = Array.from({ length: keptCommands + 5 }, (_, index) => String(index));
  for (const text of ran) {
    act(() => result.current.phone.run(text, [text]));
    await waitFor(() =>
      expect(result.current.phone.runs.at(-1)).toMatchObject({ text, status: 'success' }),
    );
  }
  expect(textsOf(result.current.phone)).toEqual(ran.slice(-keptCommands));
  expect(textsOf(result.current.tablet)).toEqual(['slow']);
  act(() => result.current.tablet.runs[0]?.controller.abort());
  await waitFor(() => expect(result.current.tablet.runs[0]?.status).toBe('error'));
});
