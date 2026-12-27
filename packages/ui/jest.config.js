const { againWhatFailed } = require('./jest/again');
const { inTurn } = require('./jest/in-turn');

module.exports = inTurn(againWhatFailed(require('./jest')));
