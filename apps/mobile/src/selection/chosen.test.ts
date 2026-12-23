import { chooseAll, chosenIn, isChosen, noneChosen, reach, turn } from './chosen';

const rows = [['1'], ['2', '2a', '2b'], ['3'], ['4'], ['5']] as const;
const [one, two, three, four, five] = rows;

test('a press adds a row with all it stands for, and a second press takes it out', () => {
  const chosen = turn(turn(noneChosen, two), four);
  expect(chosenIn(chosen, rows)).toEqual(['2', '2a', '2b', '4']);
  expect(chosenIn(turn(chosen, two), rows)).toEqual(['4']);
});

test('reaching takes everything between, in both directions, and can be corrected', () => {
  const start = turn(turn(noneChosen, one), three);
  const down = reach(start, rows, five);
  expect(chosenIn(down, rows)).toEqual(['1', '3', '4', '5']);
  expect(chosenIn(reach(down, rows, four), rows)).toEqual(['1', '3', '4']);
  expect(chosenIn(reach(down, rows, two), rows)).toEqual(['1', '2', '2a', '2b', '3']);
});

test('reaching from a row that is gone chooses only the pressed one', () => {
  const start = turn(noneChosen, ['deleted']);
  expect(chosenIn(reach(start, rows, three), rows)).toEqual(['3']);
  expect(chosenIn(reach(noneChosen, rows, three), rows)).toEqual(['3']);
});

test('what is no longer in the list does not count, and what is new in a row is not chosen', () => {
  const all = chooseAll(rows);
  expect(chosenIn(all, [one, five])).toEqual(['1', '5']);
  expect(isChosen(all, two)).toBe(true);
  expect(isChosen(all, ['new', ...two])).toBe(false);
});
