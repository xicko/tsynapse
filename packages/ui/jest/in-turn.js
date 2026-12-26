const { resolve } = require('node:path');

const usualHelpers = 2;
const longestMinutes = 30;
const repository = resolve(require.resolve('../package.json'), '../../..');
const onlyAsks = ['--help', '--listTests', '--showConfig', '--version'];
const wantedHelpers = /(?:^| )(?:--maxWorkers|-w)[= ](\d+%?)/;

const say = (words) => process.stderr.write(`tsynapse: ${words}\n`);

async function takePlace(givenPorts) {
  const { openGuard } = await import('../../../scripts/verify/guard.mjs');
  const { capacityOf } = await import('../../../scripts/verify/schedule.mjs');
  const { placesOf, testPort } = await import('../../../scripts/verify/turn.mjs');
  const ports = givenPorts ?? placesOf(capacityOf(), testPort);
  const guard = openGuard({
    ports,
    alone: false,
    folder: repository,
    minutes: longestMinutes,
    onWait: ({ folder }) =>
      say(`app tests of agents take turns, these wait for the ones in ${folder}`),
    onLost: () => undefined,
  });
  try {
    await guard.ready;
    guard.letExit();
  } catch (error) {
    say(`the app tests start without a turn: ${error.message}`);
  }
}

function refuseMore(command, mostHelpers) {
  const wanted = wantedHelpers.exec(command)?.[1];
  if (wanted === undefined || (!wanted.endsWith('%') && Number(wanted) <= mostHelpers)) return;
  throw new Error(
    `An agent runs the app tests with at most ${mostHelpers} helpers. Leave out --maxWorkers.`,
  );
}

let place;

exports.inTurn = (config, ports) => async () => {
  const command = process.argv.slice(2);
  if (!process.env.AGENT_SESSION_ID || command.some((word) => onlyAsks.includes(word)))
    return config;
  const maxWorkers = Number(process.env.APP_TEST_HELPERS) || usualHelpers;
  refuseMore(command.join(' '), maxWorkers);
  if (!process.env.TSYN_HEAVY_TURN) place ??= takePlace(ports);
  await place;
  return { ...config, maxWorkers };
};
