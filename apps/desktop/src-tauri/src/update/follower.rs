use std::{future::Future, time::Duration};

use serde::Serialize;
use tauri::async_runtime;
use tokio::{
    sync::mpsc,
    time::{Instant, sleep},
};

use crate::{
    error::{Error, Result},
    leaving::Consent,
    words::Reason,
};

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize)]
#[serde(tag = "step", rename_all = "kebab-case")]
pub enum Step {
    #[default]
    Unknown,
    HubAway {
        reason: String,
    },
    NothingNewer,
    OnHub {
        release: String,
    },
    PutOff {
        release: String,
    },
    Downloading {
        release: String,
        percent: u8,
    },
    Ready {
        release: String,
        reason: String,
    },
    Installing {
        release: String,
    },
    Failed {
        release: String,
        reason: String,
    },
}

#[derive(Clone, Copy)]
pub struct Pace {
    pub first_look: Duration,
    pub next_look: Duration,
    pub next_try: Duration,
    pub between_looks: Duration,
    pub after_a_miss: Duration,
    pub time_to_answer: Duration,
}

pub const PACE: Pace = Pace {
    first_look: Duration::from_secs(60),
    next_look: Duration::from_hours(24),
    next_try: Duration::from_secs(60),
    between_looks: Duration::from_secs(60),
    after_a_miss: Duration::from_mins(10),
    time_to_answer: Duration::from_mins(10),
};

pub trait Source: Send + Sync + 'static {
    type Update: Send + Sync;

    fn look(&self) -> impl Future<Output = Result<Option<Self::Update>>> + Send;
    fn name(update: &Self::Update) -> String;
    fn download(&self, update: &Self::Update) -> impl Future<Output = Result<Vec<u8>>> + Send;
    fn installs_by_itself(&self) -> bool;
    fn asks(&self, release: &str) -> impl Future<Output = bool> + Send;
    fn is_put_off(&self, release: &str) -> bool;
    fn put_off(&self, release: &str);
    fn obstacle(&self) -> impl Future<Output = Option<String>> + Send;
    fn rest(&self) -> impl Future<Output = Option<String>> + Send;
    fn consent(&self) -> impl Future<Output = Consent> + Send;
    fn install(
        &self,
        update: &Self::Update,
        content: Vec<u8>,
        is_pressed: bool,
    ) -> impl Future<Output = Result<()>> + Send;
    fn tell(&self, step: Step);
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum News {
    Fresh,
    Old,
    Missing,
}

#[derive(Clone, Copy)]
enum Moment {
    BeforeTheFile,
    WithTheFile,
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum Wish {
    Linked,
    Look,
    Install,
    Later,
}

pub struct Follower {
    wishes: mpsc::UnboundedSender<Wish>,
}

impl Follower {
    pub fn new(source: impl Source, came_back: Option<Failure>, pace: Pace) -> Self {
        let (wishes, wished) = mpsc::unbounded_channel();
        async_runtime::spawn(Round::new(source, came_back, pace).follow(wished));
        Self { wishes }
    }

    pub fn linked(&self) {
        self.wish(Wish::Linked);
    }

    pub fn look(&self) {
        self.wish(Wish::Look);
    }

    pub fn install(&self) {
        self.wish(Wish::Install);
    }

    pub fn later(&self) {
        self.wish(Wish::Later);
    }

    fn wish(&self, wish: Wish) {
        if self.wishes.send(wish).is_err() {
            log::error!("nothing looks for updates any more");
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Failure {
    pub release: String,
    pub reason: String,
}

struct Found<Update> {
    update: Update,
    release: String,
}

struct Round<S: Source> {
    source: S,
    pace: Pace,
    found: Option<Found<S::Update>>,
    came_back: Option<Failure>,
    failed: Option<(Failure, Instant)>,
    looked_at: Option<Instant>,
    asked: Option<(String, Instant)>,
    waits_for_rest: bool,
    next_look: Duration,
}

impl<S: Source> Round<S> {
    fn new(source: S, came_back: Option<Failure>, pace: Pace) -> Self {
        if let Some(Failure { release, reason }) = came_back.clone() {
            source.tell(Step::Failed { release, reason });
        }
        Self {
            source,
            next_look: pace.next_look,
            pace,
            found: None,
            came_back,
            failed: None,
            looked_at: None,
            asked: None,
            waits_for_rest: false,
        }
    }

    async fn follow(mut self, mut wished: mpsc::UnboundedReceiver<Wish>) {
        let mut pause = self.pace.first_look;
        loop {
            let wish = tokio::select! {
                wish = wished.recv() => match wish {
                    Some(wish) => Some(wish),
                    None => return,
                },
                () = sleep(pause) => None,
            };
            self.go(wish).await;
            pause = if self.waits_for_rest {
                self.pace.next_try
            } else {
                self.next_look
            };
        }
    }

    async fn go(&mut self, wish: Option<Wish>) {
        if wish == Some(Wish::Later) {
            self.put_off();
            return;
        }
        let is_pressed = wish == Some(Wish::Install);
        let news = if self.must_look(wish) {
            self.look().await
        } else {
            News::Old
        };
        self.next_look = match news {
            News::Fresh => self.pace.next_look,
            News::Old => self.pace.between_looks,
            News::Missing => self.pace.after_a_miss,
        };
        self.waits_for_rest = false;
        if let Some(found) = self.found.take() {
            self.found = self.bring(found, is_pressed, news).await;
        }
    }

    fn must_look(&self, wish: Option<Wish>) -> bool {
        let looked_within = |time| self.looked_at.is_some_and(|at| at.elapsed() < time);
        match wish {
            Some(Wish::Install | Wish::Look | Wish::Later) => true,
            Some(Wish::Linked) => !looked_within(self.pace.between_looks),
            None => !self.waits_for_rest || !looked_within(self.pace.next_look),
        }
    }

    async fn look(&mut self) -> News {
        self.looked_at = Some(Instant::now());
        match self.source.look().await {
            Ok(Some(update)) => {
                let release = S::name(&update);
                self.found = Some(Found { update, release });
                News::Fresh
            }
            Ok(None) => {
                self.found = None;
                self.source.tell(Step::NothingNewer);
                News::Fresh
            }
            Err(error) => {
                log::warn!("the hub was not asked for a new version: {error}");
                self.source.tell(Step::HubAway {
                    reason: error.said(),
                });
                News::Missing
            }
        }
    }

    fn may_load(&mut self, news: News) -> bool {
        if news == News::Old {
            self.looked_at = None;
            self.waits_for_rest = true;
        }
        news == News::Fresh
    }

    async fn bring(
        &mut self,
        found: Found<S::Update>,
        is_pressed: bool,
        news: News,
    ) -> Option<Found<S::Update>> {
        let release = found.release.clone();
        let mut consent = Consent::Unneeded;
        if is_pressed {
            if !self.may_load(news) {
                return Some(found);
            }
            consent = self.source.consent().await;
            if consent == Consent::Refused {
                return Some(self.let_it_run(found));
            }
        } else {
            if let Some(Failure { release, reason }) = self.failure_of(&release) {
                self.source.tell(Step::Failed { release, reason });
                return Some(found);
            }
            if self.source.is_put_off(&release) {
                self.source.tell(Step::PutOff { release });
                return Some(found);
            }
            if !self.source.installs_by_itself() {
                self.source.tell(Step::OnHub {
                    release: release.clone(),
                });
                self.waits_for_an_answer(&release).await;
                return Some(found);
            }
        }
        if !is_pressed
            && (self.must_wait(&release, Moment::BeforeTheFile).await || !self.may_load(news))
        {
            return Some(found);
        }
        let content = match self.source.download(&found.update).await {
            Ok(content) => content,
            Err(error) => {
                self.fails(release, &error);
                return Some(found);
            }
        };
        if !is_pressed && self.must_wait(&release, Moment::WithTheFile).await {
            return Some(found);
        }
        if is_pressed
            && consent == Consent::Unneeded
            && self.source.consent().await == Consent::Refused
        {
            return Some(self.let_it_run(found));
        }
        self.source.tell(Step::Installing {
            release: release.clone(),
        });
        let installed = self.source.install(&found.update, content, is_pressed);
        if let Err(error) = installed.await {
            self.fails(release, &error);
        }
        Some(found)
    }

    fn let_it_run(&mut self, found: Found<S::Update>) -> Found<S::Update> {
        let release = found.release.clone();
        self.waits_for_rest = self.source.installs_by_itself();
        self.source.tell(if self.waits_for_rest {
            Step::Ready {
                release,
                reason: Reason::WorkRuns.said(),
            }
        } else {
            Step::OnHub { release }
        });
        found
    }

    async fn must_wait(&mut self, release: &str, moment: Moment) -> bool {
        let reason = if self.waits_for_an_answer(release).await {
            Some(Reason::AskedToUpdate.said())
        } else {
            match moment {
                Moment::BeforeTheFile => self.source.obstacle().await,
                Moment::WithTheFile => self.source.rest().await,
            }
        };
        self.waits_for_rest = reason.is_some();
        if let Some(reason) = reason {
            let release = release.into();
            self.source.tell(Step::Ready { release, reason });
        }
        self.waits_for_rest
    }

    async fn waits_for_an_answer(&mut self, release: &str) -> bool {
        if let Some((asked, at)) = &self.asked
            && asked == release
            && at.elapsed() < self.pace.next_look
        {
            return at.elapsed() < self.pace.time_to_answer;
        }
        let asks = self.source.asks(release).await;
        if asks {
            self.asked = Some((release.into(), Instant::now()));
        }
        asks
    }

    fn put_off(&mut self) {
        let Some(found) = &self.found else { return };
        let release = found.release.clone();
        self.source.put_off(&release);
        self.waits_for_rest = false;
        self.asked = None;
        self.source.tell(Step::PutOff { release });
    }

    fn failure_of(&self, release: &str) -> Option<Failure> {
        let recent = self
            .failed
            .as_ref()
            .filter(|(_, at)| at.elapsed() < self.pace.next_look)
            .map(|(failure, _)| failure);
        recent
            .into_iter()
            .chain(self.came_back.as_ref())
            .find(|failure| failure.release == release)
            .cloned()
    }

    fn fails(&mut self, release: String, error: &Error) {
        log::error!("version {release} was not installed: {error}");
        let reason = error.said();
        if !matches!(error, Error::HubSilent) {
            let failure = Failure {
                release: release.clone(),
                reason: reason.clone(),
            };
            self.failed = Some((failure, Instant::now()));
        }
        self.source.tell(Step::Failed { release, reason });
    }
}

#[cfg(test)]
mod tests;
