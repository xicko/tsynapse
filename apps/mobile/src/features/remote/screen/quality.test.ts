import { choiceNamed, createPace, levels } from './quality';

function createLine() {
  let clock = 1_000_000;
  let sent = 0;
  const pace = createPace(() => clock);
  const watch = (seconds: number, { lag = 0, size = 8_000, pictures = 30 } = {}) => {
    for (let second = 0; second < seconds; second += 1) {
      for (let picture = 0; picture < pictures; picture += 1) {
        clock += 1000 / pictures;
        sent = clock - lag;
        pace.arrive(sent, size);
      }
      pace.review();
    }
    return pace.current();
  };
  return { pace, watch, sleep: (seconds: number) => (clock += seconds * 1000) };
}

test('a calm line gets better pictures step by step, up to what the window can show', () => {
  const { pace, watch } = createLine();
  expect(pace.current()).toEqual(levels[3]);
  expect(watch(10)).toEqual(levels[3]);
  expect(watch(4)).toEqual(levels[4]);
  expect(watch(30)).toEqual(levels[5]);
  pace.fit(750);
  expect(pace.current()).toEqual({ longestSide: 800, bitRate: 2_000_000, framesPerSecond: 60 });
  pace.fit(4000);
  expect(pace.current()).toEqual(levels[5]);
});

test('a small window needs no better picture than it can show', () => {
  const { pace, watch } = createLine();
  pace.fit(750);
  const enough = { longestSide: 800, bitRate: 2_000_000, framesPerSecond: 60 };
  expect(watch(60)).toEqual(enough);
  pace.fit(1900);
  expect(pace.current()).toEqual(levels[3]);
});

test('a line that falls behind gets what it can carry', () => {
  const { watch } = createLine();
  watch(2);
  watch(1, { lag: 400, size: 5_000 });
  expect(watch(1, { lag: 600, size: 5_000 })).toEqual(levels[1]);
});

test('a short hiccup changes nothing', () => {
  const { watch } = createLine();
  watch(3);
  watch(1, { lag: 500 });
  expect(watch(1)).toEqual(levels[3]);
});

test('missing pictures count as a line that falls behind', () => {
  const { pace, watch } = createLine();
  watch(2);
  pace.fault();
  pace.review();
  expect(pace.current()).toEqual(levels[2]);
});

test('a better picture that did not work is tried later and later', () => {
  const { watch } = createLine();
  expect(watch(13)).toEqual(levels[4]);
  watch(1);
  watch(2, { lag: 600, size: 30_000 });
  expect(watch(1)).toEqual(levels[3]);
  expect(watch(15)).toEqual(levels[3]);
  expect(watch(12)).toEqual(levels[4]);
});

test('a still screen says nothing about the line', () => {
  const { pace, sleep } = createLine();
  sleep(600);
  expect(pace.review()).toEqual(levels[3]);
});

test('a quality chosen by hand stays', () => {
  const { pace, watch } = createLine();
  pace.choose('low');
  expect(watch(60)).toEqual(levels[1]);
  expect(watch(5, { lag: 900 })).toEqual(levels[1]);
  pace.choose('automatic');
  expect(choiceNamed('low')).toBe('low');
  expect(choiceNamed('best')).toBe('automatic');
});
