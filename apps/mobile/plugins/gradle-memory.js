const { withGradleProperties } = require('expo/config-plugins');

const key = 'org.gradle.jvmargs';
const value = '-Xmx2048m -XX:MaxMetaspaceSize=1g';

module.exports = (config) =>
  withGradleProperties(config, (change) => {
    const others = change.modResults.filter((line) => line.key !== key);
    change.modResults = [...others, { type: 'property', key, value }];
    return change;
  });
