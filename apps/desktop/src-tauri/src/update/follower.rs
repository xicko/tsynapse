use std::{future::Future, time::Duration};

use serde::Serialize;
use tauri::async_runtime;
use tokio::{
    sync::mpsc,
    time::{Instant, sleep},
};

use crate::error::Result;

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
}

pub const PACE: Pace = Pace {
    first_look: Duration::from_secs(60),
    next_look: Duration::from_secs(24 * 60 * 60),
    next_try: Duration::from_secs(60),
    between_looks: Duration::from_secs(60),
};

pub trait Source: Send + Sync + 'static {
    type Update: Send + Sync;

    fn look(&self) -> impl Future<Output = Result<Option<Self::Update>>> + Send;
    fn name(update: &Self::Update) -> String;
    fn download(&self, update: &Self::Update) -> impl Future<Output = Result<Vec<u8>>> + Send;
    fn installs_by_itself(&self) -> bool;
    fn obstacle(&self) -> impl Future<Output = Option<String>> + Send;
    fn install(
        &self,
        update: &Self::Update,
        content: Vec<u8>,
        is_pressed: bool,
    ) -> impl Future<Output = Result<()>> + Send;
    fn tell(&self, step: Step);
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum Wish {
    Linked,
    Look,
    Install,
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
    content: Option<Vec<u8>>,
}

struct Round<S: Source> {
    source: S,
    pace: Pace,
    found: Option<Found<S::Update>>,
    came_back: Option<Failure>,
    failed: Option<(Failure, Instant)>,
    looked_at: Option<Instant>,
    waits_for_rest: bool,
}

impl<S: Source> Round<S> {
    fn new(source: S, came_back: Option<Failure>, pace: Pace) -> Self {
        if let Some(Failure { release, reason }) = came_back.clone() {
            source.tell(Step::Failed { release, reason });
        }
        Self {
            source,
            pace,
            found: None,
            came_back,
            failed: None,
            looked_at: None,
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
                self.pace.next_look
            };
        }
    }

    async fn go(&mut self, wish: Option<Wish>) {
        let is_pressed = wish == Some(Wish::Install);
        if self.must_look(wish) && !self.look().await {
            self.waits_for_rest = false;
            return;
        }
        self.waits_for_rest = false;
        if let Some(found) = self.found.take() {
            self.found = self.bring(found, is_pressed).await;
        }
    }

    fn must_look(&self, wish: Option<Wish>) -> bool {
        let looked_within = |time| self.looked_at.is_some_and(|at| at.elapsed() < time);
        match wish {
            Some(Wish::Install) => !self.waits_for_rest,
            Some(Wish::Look) => true,
            Some(Wish::Linked) => !looked_within(self.pace.between_looks),
            None => !self.waits_for_rest || !looked_within(self.pace.next_look),
        }
    }

    async fn look(&mut self) -> bool {
        self.looked_at = Some(Instant::now());
        match self.source.look().await {
            Ok(Some(update)) => {
                let release = S::name(&update);
                if self.found.as_ref().map(|found| &found.release) != Some(&release) {
                    self.found = Some(Found {
                        update,
                        release,
                        content: None,
                    });
                }
                true
            }
            Ok(None) => {
                self.found = None;
                self.source.tell(Step::NothingNewer);
                false
            }
            Err(error) => {
                log::warn!("the hub was not asked for a new version: {error}");
                self.source.tell(Step::HubAway {
                    reason: error.to_string(),
                });
                self.found.is_some()
            }
        }
    }

    async fn bring(
        &mut self,
        mut found: Found<S::Update>,
        is_pressed: bool,
    ) -> Option<Found<S::Update>> {
        let release = found.release.clone();
        if !is_pressed {
            if let Some(Failure { release, reason }) = self.failure_of(&release) {
                self.source.tell(Step::Failed { release, reason });
                return Some(found);
            }
            if !self.source.installs_by_itself() {
                self.source.tell(Step::OnHub { release });
                return Some(found);
            }
        }
        let content = match found.content.take() {
            Some(content) => content,
            None => match self.source.download(&found.update).await {
                Ok(content) => content,
                Err(error) => {
                    self.fails(release, &error.to_string());
                    return Some(found);
                }
            },
        };
        if !is_pressed && let Some(reason) = self.source.obstacle().await {
            self.source.tell(Step::Ready { release, reason });
            self.waits_for_rest = true;
            found.content = Some(content);
            return Some(found);
        }
        self.source.tell(Step::Installing {
            release: release.clone(),
        });
        let installed = self.source.install(&found.update, content, is_pressed);
        if let Err(error) = installed.await {
            self.fails(release, &error.to_string());
        }
        Some(found)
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

    fn fails(&mut self, release: String, reason: &str) {
        log::error!("version {release} was not installed: {reason}");
        let failure = Failure {
            release: release.clone(),
            reason: reason.into(),
        };
        self.failed = Some((failure, Instant::now()));
        self.source.tell(Step::Failed {
            release,
            reason: reason.into(),
        });
    }
}

#[cfg(test)]
mod tests;
