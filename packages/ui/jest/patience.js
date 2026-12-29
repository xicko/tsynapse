const { availableParallelism, loadavg } = require('node:os');

const enough = 20_000;
const mostTimes = 6;
const waitsInATest = 4;
const timesOnCi = 3;

function patienceAt(busyness, isOnCi) {
  const times = Math.max(1, busyness, isOnCi ? timesOnCi : 0);
  const wait = Math.round(enough * Math.min(times, mostTimes));
  return { wait, test: wait * waitsInATest };
}

exports.patienceAt = patienceAt;
exports.patience = () =>
  patienceAt(loadavg()[0] / availableParallelism(), process.env.CI !== undefined);
