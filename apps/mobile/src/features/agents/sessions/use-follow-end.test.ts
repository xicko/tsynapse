import { act, renderHook } from '@testing-library/react-native';
import { createElement, type PropsWithChildren } from 'react';

import { HasKeyboard } from '@/navigation/details/side';

import { useUnfoldedStore } from '../text/unfolded-store';

import { useFollowEnd } from './use-follow-end';

const place = (offset: number, content = 2_000) => ({ offset, viewport: 600, content });

function followed() {
  const stayAtEnd = jest.fn();
  const { result } = renderHook(() => useFollowEnd());
  result.current.list.current = {
    scrollToEnd: jest.fn(),
    stayAtEnd,
    seen: () => [],
    putAt: jest.fn(),
  };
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

test('a text that unfolds holds the list where it is, and not the one beside it', () => {
  const withoutKeyboard = ({ children }: PropsWithChildren) =>
    createElement(HasKeyboard, { value: false }, children);
  const here = renderHook(() => useFollowEnd()).result;
  const beside = renderHook(() => useFollowEnd(), { wrapper: withoutKeyboard }).result;
  act(() => useUnfoldedStore.getState().toggle('a text'));
  expect(here.current.following).toBe(false);
  expect(beside.current.following).toBe(true);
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

test('rows that arrive while a bar closes are followed', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved({ offset: 1_400, viewport: 500, content: 1_900 }));
  act(() =>
    expect(end.current.moved({ offset: 1_300, viewport: 600, content: 2_000 })).toBe(false),
  );
  end.current.resized();
  expect(end.current.following).toBe(true);
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
  act(() => expect(end.current.moved({ offset: 1_250, viewport: 600, content: 2_000 })).toBe(true));
  expect(end.current.following).toBe(false);
});

test('a reader who goes up while a line opens above the list is not pulled back', () => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(place(1_400)));
  act(() => expect(end.current.moved({ offset: 1_300, viewport: 480, content: 2_000 })).toBe(true));
  end.current.resized();
  expect(end.current.following).toBe(false);
  expect(stayAtEnd).not.toHaveBeenCalled();
});

test.each([
  [
    'shrinks',
    { offset: 4_275, viewport: 201, content: 4_484 },
    { offset: 4_273, viewport: 195, content: 4_484 },
  ],
  [
    'shrinks by more',
    { offset: 1_999, viewport: 188, content: 2_208 },
    { offset: 1_997, viewport: 134, content: 2_208 },
  ],
  [
    'grows',
    { offset: 1_908, viewport: 204, content: 2_112 },
    { offset: 1_819, viewport: 293, content: 2_182 },
  ],
  [
    'grows by less',
    { offset: 1_828, viewport: 287, content: 2_115 },
    { offset: 1_825, viewport: 290, content: 2_139 },
  ],
])('a list that corrects its place while its height %s goes on following', (_, before, after) => {
  const { end, stayAtEnd } = followed();
  act(() => void end.current.moved(before));
  act(() => expect(end.current.moved(after)).toBe(false));
  expect(end.current.following).toBe(true);
  end.current.resized();
  expect(stayAtEnd).toHaveBeenCalledTimes(1);
});

test('a reader who goes up while the list gets higher is not pulled back', () => {
  const { end } = followed();
  act(() => void end.current.moved({ offset: 1_908, viewport: 204, content: 2_112 }));
  act(() => expect(end.current.moved({ offset: 1_780, viewport: 293, content: 2_182 })).toBe(true));
  expect(end.current.following).toBe(false);
});

test('a correction that comes after the change of the height goes on following', () => {
  const { end } = followed();
  act(() => void end.current.moved({ offset: 2_177, viewport: 192, content: 2_369 }));
  act(() => void end.current.moved({ offset: 2_019, viewport: 120, content: 2_208 }));
  act(() =>
    expect(end.current.moved({ offset: 2_017, viewport: 120, content: 2_208 })).toBe(false),
  );
  expect(end.current.following).toBe(true);
});

test('a reader who goes up very slowly is noticed', () => {
  const { end } = followed();
  act(() => void end.current.moved(place(1_400)));
  for (let offset = 1_398; offset >= 1_388; offset -= 2) {
    act(() => void end.current.moved(place(offset)));
  }
  expect(end.current.following).toBe(false);
});
