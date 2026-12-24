import { act, renderHook } from '@testing-library/react-native';

import { useFollowEnd } from './use-follow-end';

const place = (offset: number, content = 2_000) => ({ offset, viewport: 600, content });

function followed() {
  const scrollToEnd = jest.fn();
  const { result } = renderHook(() => useFollowEnd());
  result.current.list.current = { scrollToEnd };
  return { end: result, scrollToEnd };
}

test('what grows at the end is followed until the reader goes up', () => {
  const { end, scrollToEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  end.current.resized();
  expect(scrollToEnd).toHaveBeenCalledTimes(1);
  act(() => void end.current.moved(place(1_300)));
  end.current.resized();
  expect(scrollToEnd).toHaveBeenCalledTimes(1);
  expect(end.current.following).toBe(false);
});

test('a finger on the list is never pulled away', () => {
  const { end, scrollToEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  end.current.held(true);
  end.current.resized();
  expect(scrollToEnd).not.toHaveBeenCalled();
  act(() => void end.current.moved(place(1_390)));
  end.current.held(false);
  end.current.resized();
  expect(scrollToEnd).not.toHaveBeenCalled();
});

test('a list that was only touched goes on following', () => {
  const { end, scrollToEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  end.current.held(true);
  end.current.resized();
  end.current.held(false);
  expect(scrollToEnd).toHaveBeenCalledTimes(1);
});
