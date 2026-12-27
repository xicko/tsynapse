import { canPlay, createPlayer, type PlayerEvents } from './player';
import { createStage } from './stage';

jest.mock('./player');

const opened: PlayerEvents[] = [];
const settle = () => new Promise((done) => setTimeout(done));

function openStage() {
  const events = {
    onReady: jest.fn(),
    onShown: jest.fn(),
    onFresh: jest.fn(),
    onSlow: jest.fn(),
    onUnable: jest.fn(),
    onFit: jest.fn(),
    onMessage: jest.fn(),
  };
  const settings = { label: 'Screen of phone', focusColor: 'blue', touch: true, corner: 0 };
  const host = document.createElement('div');
  createStage(host, document.createElement('div'), settings, events);
  return events;
}

beforeEach(() => {
  opened.length = 0;
  jest.mocked(canPlay).mockReturnValue(true);
  jest.mocked(createPlayer).mockImplementation((events) => {
    opened.push(events);
    const element = document.createElement('video');
    return Promise.resolve({ element, show: jest.fn(), dispose: jest.fn() });
  });
  const ResizeObserver = jest.fn(() => ({ observe: jest.fn(), disconnect: jest.fn() }));
  Object.assign(window, { ResizeObserver });
});

test('a second player that never shows a picture ends it with a word, not with a third', async () => {
  const { onUnable } = openStage();
  await settle();
  opened.at(-1)?.onBroken();
  await settle();
  expect(onUnable).not.toHaveBeenCalled();
  opened.at(-1)?.onBroken();
  await settle();
  expect(onUnable).toHaveBeenCalledTimes(1);
  expect(opened).toHaveLength(2);
});

test('a player that showed pictures is replaced each time', async () => {
  const { onUnable, onFresh } = openStage();
  for (let time = 1; time <= 3; time += 1) {
    await settle();
    opened.at(-1)?.onShown();
    opened.at(-1)?.onBroken();
  }
  await settle();
  expect(onUnable).not.toHaveBeenCalled();
  expect(onFresh).toHaveBeenCalledTimes(3);
});
