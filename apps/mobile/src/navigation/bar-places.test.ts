import { offsetToShow, placeWidths, sidesWithNotice, touchTarget, widestPlace } from './bar-places';
import { tabs } from './tabs';

const names = tabs.map(({ title }) => title);
const widthsInFont: Readonly<Record<string, number>> = {
  Devices: 3.81,
  Notifications: 6.1,
  Agents: 3.4,
  Chat: 2.26,
  Files: 2.22,
  Terminals: 4.66,
  Schedules: 5.01,
  Copied: 3.41,
  Төхөөрөмж: 5.86,
  Мэдэгдэл: 4.95,
  Агент: 2.85,
  Чат: 1.76,
  Файл: 2.59,
  Терминал: 5.01,
  Хуваарь: 4.17,
  Хуулсан: 4.2,
};
const inMongolian = Object.keys(widthsInFont).slice(names.length);
const fontSize = 11;
const sumOf = (widths: readonly number[]) => widths.reduce((total, width) => total + width, 0);

describe('the width of a place', () => {
  test.each([
    [320, 1],
    [370, 1],
    [375, 1],
    [375, 1.15],
    [412, 1.3],
    [360, 2],
    [690, 1],
  ])('in %i points with text times %d every name fits', (room, fontScale) => {
    for (const words of [names, inMongolian]) {
      const widths = placeWidths(room, words, fontScale);
      for (const [index, word] of words.entries()) {
        const width = widths[index] ?? 0;
        expect(width).toBeGreaterThanOrEqual(touchTarget);
        expect(width).toBeGreaterThan((widthsInFont[word] ?? Infinity) * fontSize * fontScale + 1);
      }
    }
  });

  test.each([
    [320, 1],
    [375, 1],
    [375, 1.15],
    [412, 1.3],
  ])('in %i points with text times %d the last one in view is cut in half', (room, fontScale) => {
    const widths = placeWidths(room, names, fontScale);
    const middles = widths.map((width, index) => sumOf(widths.slice(0, index)) + width / 2);
    expect(Math.min(...middles.map((middle) => Math.abs(middle - room)))).toBeLessThan(1);
  });

  test('when all of them fit, they share the room up to a limit', () => {
    const widths = placeWidths(690, names, 1);
    expect(sumOf(widths)).toBeGreaterThan(650);
    expect(sumOf(widths)).toBeLessThanOrEqual(690);
    expect(placeWidths(690, ['Devices', 'Files'], 1)).toEqual([widestPlace, widestPlace]);
  });
});

describe('the bar follows the open page', () => {
  const widths = [60, 90, 60, 60, 60, 70, 70, 60];
  const bar = { widths, room: 300 };

  test('and does not move while that one is in view', () => {
    expect(offsetToShow(2, { ...bar, offset: 60 })).toBe(60);
  });

  test('and shows half of the next one on either side', () => {
    expect(offsetToShow(5, { ...bar, offset: 0 })).toBe(400 + 35 - 300);
    expect(offsetToShow(2, { ...bar, offset: 200 })).toBe(150 - 45);
  });

  test('and stops at both ends', () => {
    expect(offsetToShow(0, { ...bar, offset: 200 })).toBe(0);
    expect(offsetToShow(7, { ...bar, offset: 0 })).toBe(530 - 300);
    expect(offsetToShow(7, { ...bar, room: 700, offset: 0 })).toBe(0);
  });

  test('a side with a notice out of view is marked', () => {
    const view = { offset: 100, room: 300 };
    expect(sidesWithNotice([0, 7], widths, view)).toEqual({ before: true, after: true });
    expect(sidesWithNotice([1, 4], widths, view)).toEqual({ before: false, after: false });
    expect(sidesWithNotice([], widths, view)).toEqual({ before: false, after: false });
  });
});
