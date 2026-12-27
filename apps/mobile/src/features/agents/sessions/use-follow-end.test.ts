import { act, renderHook } from '@testing-library/react-native';

import { useFollowEnd } from './use-follow-end';

const place = (offset: number, content = 2_000) => ({ offset, viewport: 600, content });

function followed() {
  const stayAtEnd = jest.fn();
  const { result } = renderHook(() => useFollowEnd());
  result.current.list.current = { scrollToEnd: jest.fn(), stayAtEnd };
  return { end: result, stayAtEnd };
}

test('what grows at the end is followed until the reader goes up', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  end.current.resized();
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
  act(() => void end.current.moved(place(1_300)));
  end.current.resized();
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
  expect(end.current.following).toBe(false);
});

test('a finger on the list is never pulled away', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  end.current.held(true);
  end.current.resized();
  expect(stayAtEnd).not.toHaveBeenCalled();
  act(() => void end.current.moved(place(1_390)));
  end.current.held(false);
  end.current.resized();
  expect(stayAtEnd).not.toHaveBeenCalled();
});

test('a list that was only touched goes on following', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  end.current.held(true);
  end.current.resized();
  end.current.held(false);
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
});

test('rows above that turn out smaller than expected are not taken for a reader who goes up', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(39_400, 40_000)));
  act(() => expect(end.current.moved(place(21_400, 22_000))).toBe(false));
  act(() => expect(end.current.moved(place(400, 1_000))).toBe(false));
  expect(end.current.following).toBe(true);
  end.current.resized();
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
});

test('a list that gets shorter while something opens above it goes on following', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  act(() =>
    expect(end.current.moved({ offset: 1_396, viewport: 580, content: 1_996 })).toBe(false),
  );
  end.current.resized();
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
  act(() => expect(end.current.moved({ offset: 1_300, viewport: 580, content: 1_990 })).toBe(true));
  expect(end.current.following).toBe(false);
});

test('a small step of the list itself is not taken for a reader when a line opens above it', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  act(() => void end.current.moved({ offset: 1_398, viewport: 480, content: 2_000 }));
  expect(end.current.following).toBe(true);
  end.current.resized();
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
});

test('a reader who goes up while a line opens above the list is not pulled back', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  act(() => expect(end.current.moved({ offset: 1_300, viewport: 480, content: 2_000 })).toBe(true));
  end.current.resized();
  expect(end.current.following).toBe(false);
  expect(stayAtEnd).not.toHaveBeenCalled();
});
