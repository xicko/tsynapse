import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { phone, resetPhone, tsynapseNative } from '@/testing/fake-phone';

import { useServiceState } from './service-state';

const queryClient = new QueryClient();

function Client({ children }: { readonly children: ReactNode }) {
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

beforeEach(() => {
  resetPhone();
  jest.useFakeTimers();
});

afterEach(() => {
  queryClient.clear();
  jest.restoreAllMocks();
  jest.useRealTimers();
});

test('draws again only when something of the phone changed', async () => {
  const { services } = tsynapseNative;
  if (!services) throw new Error('the stand-in has services');
  const readState = jest
    .spyOn(services, 'readState')
    .mockImplementation(() => Promise.resolve({ ...phone.state }));
  const draw = jest.fn(() => useServiceState(services));
  const { result } = renderHook(draw, { wrapper: Client });
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(result.current.data?.mirrorAllowed).toBe(true);

  const [reads, draws] = [readState.mock.calls.length, draw.mock.calls.length];
  await act(() => jest.advanceTimersByTimeAsync(60_000));
  expect(readState.mock.calls.length).toBeGreaterThan(reads + 10);
  expect(draw).toHaveBeenCalledTimes(draws);

  phone.state = { ...phone.state, mirrorAllowed: false };
  await act(() => jest.advanceTimersByTimeAsync(6_000));
  expect(result.current.data?.mirrorAllowed).toBe(false);
  expect(draw).toHaveBeenCalledTimes(draws + 1);
});
