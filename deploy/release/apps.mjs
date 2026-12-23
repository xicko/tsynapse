import { androidKey, buildAndroid, findSdk, hasPushMessages } from './android.mjs';
import { buildDesktop, desktopKey, desktopTargets } from './desktop.mjs';

const withoutKeys = 'left out, an unsigned release has no apps';

export async function planApps({ own, unsigned, withoutAndroid, desktop }) {
  if (desktop && unsigned) throw new Error('--desktop needs a signed release');
  return {
    android: await planAndroid({ own, unsigned, withoutAndroid }),
    desktop: await planDesktop({ own, unsigned, wanted: desktop }),
  };
}

async function planAndroid({ own, unsigned, withoutAndroid }) {
  if (unsigned) return { summary: [`Android app: ${withoutKeys}`] };
  if (withoutAndroid) return { summary: ['Android app: left out, as you asked'] };
  const sdk = findSdk();
  if (!sdk) {
    return {
      summary: [
        'Android app: left out, there is no Android SDK here. Set ANDROID_HOME to its folder',
      ],
    };
  }
  const summary = ['Android app: in the release, phones that have it from a release follow'];
  if (!hasPushMessages()) {
    summary.push(
      'Android app: without push messages, because apps/mobile/google-services.json is missing',
    );
  }
  return { sdk, key: await androidKey(own), summary };
}

async function planDesktop({ own, unsigned, wanted }) {
  if (unsigned) return { summary: [`Desktop app: ${withoutKeys}`] };
  if (!wanted) return { summary: ['Desktop app: left out, --desktop adds it'] };
  const { ready, missing } = desktopTargets();
  const summary = ready.map(({ triple }) => `Desktop app: in the release for ${triple}`);
  for (const triple of missing) {
    summary.push(`Desktop app: left out for ${triple}. Run: rustup target add ${triple}`);
  }
  return { targets: ready, key: await desktopKey(own), summary };
}

export async function buildApps(plan, { version, builtAt, folder }) {
  const apps = [];
  const { sdk, key } = plan.android;
  if (sdk) apps.push(await buildAndroid({ sdk, key, version, builtAt, folder }));
  for (const target of plan.desktop.targets ?? []) {
    const options = { target, key: plan.desktop.key, version, builtAt, folder };
    apps.push(...(await buildDesktop(options)));
  }
  return apps;
}

export function hasNewKey(plan) {
  return Boolean(plan.android.key?.isNew || plan.desktop.key?.isNew);
}

export function summaryOf(plan) {
  return [...plan.android.summary, ...plan.desktop.summary].join('\n');
}
