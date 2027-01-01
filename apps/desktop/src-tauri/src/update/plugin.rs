use std::{
    sync::{
        Arc,
        atomic::{AtomicBool, Ordering},
    },
    time::{Duration, SystemTime},
};

use tauri::{AppHandle, Manager, Runtime};
use tauri_plugin_updater::{Error as UpdaterError, Update, UpdaterExt};
use tokio::{
    sync::Notify,
    task::JoinSet,
    time::{sleep, timeout},
};

use super::{
    follower::{Source, Step},
    place::{at_hub, is_safe, question as question_for},
    question, system,
};
use crate::{
    comeback::Comeback,
    desktop::Desktop,
    error::{Error, Result},
    leaving::{self, Consent, Way},
    settings::PutOff,
    stage, tray,
};

const HEAD_START: Duration = Duration::from_millis(2_500);
const LONGEST_LOOK: Duration = Duration::from_secs(30);
const LONGEST_SILENCE: Duration = Duration::from_secs(30);
const LONGEST_DOWNLOAD: Duration = Duration::from_secs(3_600);
const LARGEST_FILE: usize = 500 << 20;

async fn look<R: Runtime>(
    app: &AppHandle<R>,
    hub: &str,
    package: &'static str,
    before_exit: impl Fn() + Send + Sync + 'static,
) -> Result<Option<Update>> {
    let question = question_for(hub, package)?;
    if !is_safe(&question).await {
        return Err(Error::HubOutside);
    }
    let updater = app
        .updater_builder()
        .endpoints(vec![question])?
        .no_proxy()
        .timeout(LONGEST_DOWNLOAD)
        .configure_client(|client| client.read_timeout(LONGEST_SILENCE))
        .on_before_exit(before_exit)
        .build()?;
    let found = match timeout(LONGEST_LOOK, updater.check()).await {
        Ok(Err(UpdaterError::ReleaseNotFound)) => None,
        Ok(found) => found.map_err(told)?,
        Err(_) => return Err(Error::HubSilent),
    };
    if let Some(mut update) = found {
        update.download_url = at_hub(hub, update.download_url.path())?;
        return Ok(Some(update));
    }
    Ok(None)
}

async fn look_at_each<R: Runtime>(
    app: &AppHandle<R>,
    addresses: Vec<String>,
    package: &'static str,
    before_exit: impl Fn() + Clone + Send + Sync + 'static,
) -> Result<Option<Update>> {
    let mut looks = JoinSet::new();
    let mut wait = Duration::ZERO;
    for address in addresses {
        let (app, before_exit) = (app.clone(), before_exit.clone());
        looks.spawn(async move {
            sleep(wait).await;
            look(&app, &address, package, before_exit).await
        });
        wait += HEAD_START;
    }
    let mut failure = Error::HubSilent;
    while let Some(ended) = looks.join_next().await {
        match ended {
            Ok(Ok(found)) => return Ok(found),
            Ok(Err(error)) => failure = error,
            Err(error) => log::error!("the look for an update ended early: {error}"),
        }
    }
    Err(failure)
}

async fn download(
    update: &Update,
    largest: usize,
    progress: impl Fn(usize, Option<u64>) + Send,
) -> Result<Vec<u8>> {
    let too_large = Notify::new();
    let mut received = 0;
    let content = update.download(
        |length, total| {
            received += length;
            if received > largest {
                too_large.notify_one();
            }
            progress(received, total);
        },
        || {},
    );
    tokio::select! {
        biased;
        () = too_large.notified() => Err(Error::TooLarge),
        content = content => match content.map_err(told)? {
            content if content.len() > largest => Err(Error::TooLarge),
            content => Ok(content),
        },
    }
}

fn told(error: UpdaterError) -> Error {
    log::warn!("the update did not arrive: {error}");
    match error {
        UpdaterError::Reqwest(_) | UpdaterError::Network(_) => Error::HubSilent,
        UpdaterError::Minisign(_)
        | UpdaterError::Base64(_)
        | UpdaterError::SignatureUtf8(_)
        | UpdaterError::MissingSignedVersion
        | UpdaterError::SignedVersionMismatch { .. } => Error::Untrusted,
        other => Error::Update(other),
    }
}

fn name(update: &Update) -> String {
    let release = update.body.clone().filter(|release| !release.is_empty());
    release.unwrap_or_else(|| update.version.clone())
}

pub struct Shop {
    pub app: AppHandle,
    pub desktop: Arc<Desktop>,
    pub package: &'static str,
    pub rests: AtomicBool,
}

impl Shop {
    async fn stay(&self) {
        if self.rests.swap(false, Ordering::SeqCst) {
            self.desktop.end_programs().await;
        }
        self.desktop.start_programs_again().await;
        tray::show_or_log(&self.app, self.desktop.settings().tray);
    }
}

impl Source for Shop {
    type Update = Update;

    async fn look(&self) -> Result<Option<Update>> {
        let settings = self.desktop.settings();
        let Some(hub) = settings.hub else {
            return Ok(None);
        };
        let addresses = [vec![hub], settings.other_addresses].concat();
        let leaving = (self.app.clone(), Arc::clone(&self.desktop));
        let before_exit = move || super::make_room(&leaving.0, &leaving.1);
        let found = look_at_each(&self.app, addresses, self.package, before_exit).await?;
        system::reached_the_hub(&self.app);
        Ok(found)
    }

    fn name(update: &Update) -> String {
        name(update)
    }

    async fn download(&self, update: &Update) -> Result<Vec<u8>> {
        let release = name(update);
        let shown = std::sync::atomic::AtomicU8::new(0);
        self.tell(Step::Downloading {
            release: release.clone(),
            percent: 0,
        });
        download(update, LARGEST_FILE, |received, total| {
            let percent = percent_of(received, total);
            if percent >= shown.load(Ordering::Relaxed).saturating_add(5) {
                shown.store(percent, Ordering::Relaxed);
                let release = release.clone();
                self.tell(Step::Downloading { release, percent });
            }
        })
        .await
    }

    fn installs_by_itself(&self) -> bool {
        self.desktop.settings().update_by_itself && system::works_by_itself()
    }

    async fn asks(&self, release: &str) -> bool {
        if !self.desktop.settings().notifications || stage::asks_about_the_update(&self.app).await {
            return false;
        }
        question::ask(&self.app, release, self.installs_by_itself());
        true
    }

    fn is_put_off(&self, release: &str) -> bool {
        let put_off = self.desktop.settings().update_put_off;
        put_off.is_some_and(|put_off| put_off.holds(release, SystemTime::now()))
    }

    fn put_off(&self, release: &str) {
        let put_off = PutOff::new(release, SystemTime::now());
        let saved = self.desktop.change(|settings| {
            settings.update_put_off = Some(put_off);
            Ok(())
        });
        if let Err(error) = saved {
            log::error!("the update was not put off: {error}");
        }
    }

    async fn obstacle(&self) -> Option<String> {
        if let Some(reason) = stage::in_use(&self.app).await {
            return Some(reason.said());
        }
        self.desktop.could_rest().await
    }

    async fn rest(&self) -> Option<String> {
        if let Some(reason) = stage::in_use(&self.app).await {
            return Some(reason.said());
        }
        let obstacle = self.desktop.rest().await;
        self.rests.store(obstacle.is_none(), Ordering::SeqCst);
        obstacle
    }

    async fn consent(&self) -> Consent {
        leaving::consent(&self.app, Way::Update).await
    }

    async fn install(&self, update: &Update, content: Vec<u8>, is_pressed: bool) -> Result<()> {
        let comeback = self.app.state::<Comeback>();
        if is_pressed {
            comeback.plan().map_err(UpdaterError::Io)?;
        }
        if let Err(error) = system::replace(&self.app, update, name(update), content).await {
            comeback.take();
            self.stay().await;
            return Err(error);
        }
        Ok(())
    }

    fn tell(&self, step: Step) {
        self.desktop.set_update(step);
    }
}

fn percent_of(received: usize, total: Option<u64>) -> u8 {
    let received = u64::try_from(received).unwrap_or(u64::MAX);
    let total = total.unwrap_or_default().max(1);
    u8::try_from(received.saturating_mul(100) / total)
        .unwrap_or(100)
        .min(100)
}

#[cfg(test)]
mod tests;
