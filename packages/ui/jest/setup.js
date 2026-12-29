const { configure } = require('@testing-library/react-native');

const { patience } = require('./patience');

jest.mock('react-native-worklets', () => ({
  ...jest.requireActual('react-native-worklets'),
  getUIRuntimeHolder: () => ({}),
}));
jest.mock('react-native-keyboard-controller', () =>
  jest.requireActual('react-native-keyboard-controller/jest'),
);

jest.mock('@lodev09/react-native-true-sheet', () => require('./true-sheet'));

performance.now = Date.now;

require('react-native-gesture-handler/jestSetup');
require('react-native-reanimated').setUpTests();
require('./told-in-short');

configure({ asyncUtilTimeout: patience().wait });
