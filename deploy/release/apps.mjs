import {
  androidKey,
  buildAndroid,
  checkAndroidTools,
  findSdk,
  hasPushMessages,
} from './android.mjs';
import { buildDesktop, desktopKey } from './desktop.mjs';
import { macCertificate } from './mac-certificate.mjs';
import { planPages } from './pages.mjs';
import { desktopTargets } from './targets.mjs';

const withoutKeys = 'left out, an unsigned release has no apps';

const withoutMacs = [
  'Desktop app: left out for macOS, only a Mac can build it. The hub keeps offering the last one',
  'Desktop app: a Mac with the same keys adds it later with: pnpm release --only-macos --install',
];

export async function planApps({ own, unsigned, withoutAndroid, desktop }) {
  if (desktop && unsigned) throw new Error('--desktop needs a signed release');
  return {
    android: await planAndroid({ own, unsigned, withoutAndroid }),
    desktop: await planDesktop({ own, unsigned, wanted: desktop }),
  };
}

export async function planMacApp({ own, unsigned, targets = desktopTargets() }) {
  if (unsigned) throw new Error('--only-macos needs the keys of the release');
  if (!targets.buildsForMacs) throw new Error('the app for macOS can only be built on a Mac');
  const isForMac = ({ os }) => os === 'darwin';
  const chosen = {
    ...targets,
    ready: targets.ready.filter(isForMac),
    missing: targets.missing.filter(isForMac),
  };
  if (chosen.ready.length === 0) {
    throw new Error(`there is no Rust for a Mac here. Run: ${chosen.missing[0].command}`);
  }
  return { android: { summary: [] }, desktop: await planTargets(own, chosen) };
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
  const java = await checkAndroidTools(sdk);
  const summary = ['Android app: in the release, phones that have it from a release follow'];
  if (!hasPushMessages()) {
    summary.push(
      'Android app: without push messages, because apps/mobile/google-services.json is missing',
    );
  }
  const { engine, summary: aboutPages } = await planPages(sdk);
  summary.push(...aboutPages);
  return { sdk, java, engine, key: await androidKey(own), summary };
}

async function planDesktop({ own, unsigned, wanted }) {
  if (unsigned) return { summary: [`Desktop app: ${withoutKeys}`] };
  if (!wanted) return { summary: ['Desktop app: left out, --desktop adds it'] };
  return planTargets(own, desktopTargets());
}

async function planTargets(own, { ready, missing, buildsForMacs }) {
  const summary = ready.map(({ triple }) => `Desktop app: in the release for ${triple}`);
  for (const { triple, command } of missing) {
    summary.push(`Desktop app: left out for ${triple}. Run: ${command}`);
  }
  if (!buildsForMacs) summary.push(...withoutMacs);
  const key = await desktopKey(own);
  const certificate = ready.some(({ os }) => os === 'darwin')
    ? await macCertificate(own)
    : undefined;
  return { targets: ready, key, certificate, summary };
}

export async function buildApps(plan, { version, builtAt, folder }) {
  const apps = [];
  const { sdk, java, engine, key } = plan.android;
  if (sdk) apps.push(await buildAndroid({ sdk, java, engine, key, version, builtAt, folder }));
  for (const target of plan.desktop.targets ?? []) {
    const { key: desktop, certificate } = plan.desktop;
    const options = { target, key: desktop, certificate, version, builtAt, folder };
    apps.push(...(await buildDesktop(options)));
  }
  return apps;
}

export function hasNewKey(plan) {
  return [plan.android.key, plan.desktop.key, plan.desktop.certificate].some((one) => one?.isNew);
}

export function summaryOf(plan) {
  return [...plan.android.summary, ...plan.desktop.summary].join('\n');
}
