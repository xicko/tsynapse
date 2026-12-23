const { withAppBuildGradle } = require('expo/config-plugins');

const settings = `
def tsynapseKeystore = System.getenv('TSYN_ANDROID_KEYSTORE')
if (tsynapseKeystore) {
    android {
        defaultConfig {
            versionCode System.getenv('TSYN_ANDROID_VERSION_CODE').toInteger()
            versionName System.getenv('TSYN_RELEASE')
        }
        signingConfigs {
            tsynapse {
                storeFile file(tsynapseKeystore)
                storePassword System.getenv('TSYN_ANDROID_KEYSTORE_PASSWORD')
                keyAlias System.getenv('TSYN_ANDROID_KEY_ALIAS')
                keyPassword System.getenv('TSYN_ANDROID_KEYSTORE_PASSWORD')
            }
        }
        buildTypes {
            release {
                signingConfig signingConfigs.tsynapse
            }
        }
    }
}
`;

module.exports = (config) =>
  withAppBuildGradle(config, (change) => {
    const { language, contents } = change.modResults;
    if (language !== 'groovy') throw new Error('the Gradle file of the app is not in Groovy');
    if (!contents.includes(settings)) change.modResults.contents = contents + settings;
    return change;
  });
