export function open() {
  require('expo-router/entry');
  require('../app/_layout');
  require('../app/(hub)/_layout');
  require('../app/(hub)/(tabs)/_layout');
}
