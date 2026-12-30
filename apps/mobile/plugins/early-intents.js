const { withMainActivity } = require('expo/config-plugins');

const start = 'class MainActivity : ReactActivity() {\n';
const name = 'wasInFront';
const code = `  private var ${name} = false

  override fun onResume() {
    super.onResume()
    ${name} = true
  }

  override fun onNewIntent(intent: android.content.Intent) {
    if (${name}) super.onNewIntent(intent) else setIntent(intent)
  }

`;

function keepEarlyIntents(change) {
  const { contents } = change.modResults;
  if (contents.includes(name)) return change;
  if (!contents.includes(start) || contents.includes('fun onNewIntent')) {
    throw new Error('Expo writes another MainActivity now. See plugins/early-intents.js');
  }
  change.modResults.contents = contents.replace(start, () => start + code);
  return change;
}

module.exports = (config) => withMainActivity(config, keepEarlyIntents);
