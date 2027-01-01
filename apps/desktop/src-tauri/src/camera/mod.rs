mod bell;
mod lens;
mod line;
#[cfg(any(test, feature = "made-up-camera"))]
mod made_up;
mod notice;
mod picture;
mod reader;
#[cfg_attr(target_os = "macos", path = "mac.rs")]
#[cfg_attr(windows, path = "windows.rs")]
mod system;
mod talk;

use std::{io, path::PathBuf, process::ExitCode, sync::Arc};

use tauri::{
    AppHandle, Manager, RunEvent, WindowEvent,
    async_runtime::{spawn, spawn_blocking},
};
use tokio::{
    process::Command,
    sync::{Mutex as Turn, watch},
    task::JoinSet,
};

#[cfg(feature = "made-up-camera")]
use self::made_up::{MadeUp as Eye, ask, list, refusal};
#[cfg(not(feature = "made-up-camera"))]
use self::{
    lens::Nokhwa as Eye,
    system::{ask, list, refusal},
};
use self::{
    line::{House, Signals, keep},
    notice::Notice,
    talk::{List, Looker},
};
pub use self::{
    notice::{SCHEME, serve},
    reader::is_asked_for,
};
use crate::{
    desktop::Desktop,
    error::Result,
    window::{LABEL, LOOKED_AT, in_front},
};

const FOLDER_OF_THE_NODE: &str = "tsynapse";

pub struct Cameras {
    app: AppHandle,
    folder: PathBuf,
    signals: Arc<Signals>,
    wanted: watch::Sender<bool>,
    notice: Arc<Notice>,
    question: Turn<()>,
}

pub fn read() -> ExitCode {
    reader::read::<Eye>()
}

pub fn about(app: &AppHandle) -> Result<impl Fn(bool) + Send + Sync + 'static> {
    let cameras = Arc::new(Cameras {
        app: app.clone(),
        folder: app.path().config_dir()?.join(FOLDER_OF_THE_NODE),
        signals: Arc::default(),
        wanted: watch::Sender::new(false),
        notice: Arc::new(Notice::new(app.clone())),
        question: Turn::default(),
    });
    app.manage(Arc::clone(&cameras));
    spawn(Arc::clone(&cameras).run());
    Ok(move |wanted| {
        cameras.wanted.send_if_modified(|before| {
            let is_new = *before != wanted;
            *before = wanted;
            is_new
        });
    })
}

pub async fn ask_the_system(app: &AppHandle) {
    let cameras = Arc::clone(&app.state::<Arc<Cameras>>());
    let Ok(_question) = cameras.question.try_lock() else {
        return;
    };
    if !*cameras.wanted.borrow() {
        return;
    }
    ask().await;
    cameras.tell_what_is_wrong();
    cameras.signals.changed.notify_one();
}

pub fn handle(app: &AppHandle, event: &RunEvent) {
    let Some(cameras) = app.try_state::<Arc<Cameras>>() else {
        return;
    };
    match event {
        RunEvent::WindowEvent { label, event, .. } => match (label.as_str(), event) {
            (LOOKED_AT, WindowEvent::CloseRequested { api, .. }) => {
                api.prevent_close();
                cameras.stop();
            }
            (LABEL, WindowEvent::Focused(true)) => cameras.ask_soon(),
            (label, WindowEvent::Destroyed) => cameras.notice.last_gone.note(label),
            _ => {}
        },
        RunEvent::ExitRequested {
            code: None, api, ..
        } if cameras.notice.last_gone.was_the_message() => api.prevent_exit(),
        _ => {}
    }
}

impl Cameras {
    async fn run(self: Arc<Self>) {
        let mut wanted = self.wanted.subscribe();
        while wanted.wait_for(|wanted| *wanted).await.is_ok() {
            system::listen(&self.signals);
            self.tell_what_is_wrong();
            if in_front(&self.app).is_some() {
                self.ask_soon();
            }
            let unwanted = async { wanted.wait_for(|wanted| !*wanted).await.is_ok() };
            tokio::select! {
                () = keep(&self.folder, &*self) => {}
                _ = unwanted => {}
            }
            self.tell_what_is_wrong();
        }
    }

    fn ask_soon(&self) {
        let app = self.app.clone();
        spawn(async move { ask_the_system(&app).await });
    }

    fn tell_what_is_wrong(&self) {
        if let Some(desktop) = self.app.try_state::<Arc<Desktop>>() {
            let is_wanted = *self.wanted.borrow();
            desktop.show_camera_problem(is_wanted.then(refusal).flatten());
        }
    }

    fn stop(&self) {
        self.signals.stopped.notify_one();
    }
}

impl House for Cameras {
    fn signals(&self) -> &Signals {
        &self.signals
    }

    async fn list(&self) -> List {
        self.tell_what_is_wrong();
        spawn_blocking(list).await.unwrap_or_default()
    }

    async fn show(&self, lookers: &[Looker]) -> bool {
        let (notice, lookers) = (Arc::clone(&self.notice), lookers.to_vec());
        let mut showing = JoinSet::new();
        showing.spawn(async move { notice.show(&lookers).await });
        match showing.join_next().await {
            Some(Ok(Ok(()))) => self.is_shown().await,
            Some(Ok(Err(error))) => {
                log::error!("nobody would see who looks at the camera: {error}");
                false
            }
            _ => false,
        }
    }

    async fn is_shown(&self) -> bool {
        let notice = Arc::clone(&self.notice);
        spawn_blocking(move || notice.is_shown())
            .await
            .unwrap_or_default()
    }

    fn take_away(&self) {
        self.notice.take_away();
    }

    fn reader(&self) -> io::Result<Command> {
        reader::command()
    }
}
