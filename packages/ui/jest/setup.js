const { configure } = require('@testing-library/react-native');

require('react-native-gesture-handler/jestSetup');
require('react-native-reanimated').setUpTests();

configure({ asyncUtilTimeout: 10_000 });
