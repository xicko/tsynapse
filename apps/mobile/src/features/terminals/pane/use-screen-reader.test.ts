import { act, renderHook } from '@testing-library/react-native';
import { AccessibilityInfo } from 'react-native';

import { useScreenReader } from './use-screen-reader';

afterEach(() => jest.restoreAllMocks());

test.each([true, false])('a screen reader that is %s is found by itself', async (enabled) => {
  jest.spyOn(AccessibilityInfo, 'isScreenReaderEnabled').mockResolvedValue(enabled);
  const { result } = renderHook(useScreenReader);
  expect(result.current).toBe(false);
  await act(() => Promise.resolve());
  expect(result.current).toBe(enabled);
});
