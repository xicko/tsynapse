use std::{
    env,
    path::{Path, PathBuf},
    sync::{Arc, Mutex, MutexGuard, PoisonError, Weak},
    time::{SystemTime, UNIX_EPOCH},
};

use serde::Serialize;
use tauri::ipc::Channel;

use crate::{
    clipboard::{Clipboard, Open, Told},
    error::{Error, Result},
    node::{
        Copying, Event, FoundHub, Launch, Message, News, Obstacle, Reading, Report, Status,
        Supervisor, find_hubs, inherited,
    },
    screen::System,
    settings::{Settings, SettingsFile},
    update::Step,
};

const SHARED_FROM_NOW_ON: &str = "What you copy on this computer now goes to your other devices, and what you copy there comes here. What looks like a password stays here. You can turn it off in the settings of this app.";

#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
pub struct Kept {
    id: String,
    kind: String,
    since: u64,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct View {
    #[serde(flatten)]
    settings: Settings,
    node_report: Report,
    news_status: Status,
    clipboard_problem: Option<&'static str>,
    kept: Option<Kept>,
    start_at_login: bool,
    updates: bool,
    system: &'static str,
    screens: Vec<System>,
    version: String,
    release: Option<&'static str>,
    update: Step,
}

struct State {
    view: View,
    watcher: Option<Channel<View>>,
}

pub struct Desktop {
    file: SettingsFile,
    tsyn: PathBuf,
    state: Mutex<State>,
    show_message: Box<dyn Fn(Message) + Send + Sync>,
    withdraw_messages: Box<dyn Fn(Vec<String>) + Send + Sync>,
    show_requests: Box<dyn Fn(usize) + Send + Sync>,
    start_by_itself: Box<dyn Fn() -> bool + Send + Sync>,
    linked: Box<dyn Fn() + Send + Sync>,
    clipboard: Arc<Clipboard>,
    node: Supervisor,
    news: Supervisor,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct LinkedHub {
    pub address: String,
    pub device: String,
}

pub struct Setup {
    pub file: SettingsFile,
    pub tsyn: PathBuf,
    pub start_at_login: bool,
    pub updates: bool,
    pub system: &'static str,
    pub screens: Vec<System>,
    pub version: String,
    pub release: Option<&'static str>,
    pub show_message: Box<dyn Fn(Message) + Send + Sync>,
    pub withdraw_messages: Box<dyn Fn(Vec<String>) + Send + Sync>,
    pub show_requests: Box<dyn Fn(usize) + Send + Sync>,
    pub open_clipboard: Box<Open>,
    pub start_by_itself: Box<dyn Fn() -> bool + Send + Sync>,
    pub linked: Box<dyn Fn() + Send + Sync>,
}

impl Desktop {
    pub fn start(setup: Setup) -> Arc<Self> {
        let settings = setup.file.load();
        let desktop = Arc::new_cyclic(|this: &Weak<Self>| {
            let (node_owner, news_owner, copier) = (this.clone(), this.clone(), this.clone());
            Self {
                file: setup.file,
                tsyn: setup.tsyn.clone(),
                state: Mutex::new(State {
                    view: View {
                        settings,
                        node_report: Report::default(),
                        news_status: Status::default(),
                        clipboard_problem: None,
                        kept: None,
                        start_at_login: setup.start_at_login,
                        updates: setup.updates,
                        system: setup.system,
                        screens: setup.screens,
                        version: setup.version,
                        release: setup.release,
                        update: Step::default(),
                    },
                    watcher: None,
                }),
                show_message: setup.show_message,
                withdraw_messages: setup.withdraw_messages,
                show_requests: setup.show_requests,
                start_by_itself: setup.start_by_itself,
                linked: setup.linked,
                clipboard: Clipboard::new(setup.open_clipboard, move |told| {
                    if let Some(desktop) = copier.upgrade() {
                        desktop.heard_from_the_clipboard(told);
                    }
                }),
                node: Supervisor::new(setup.tsyn.clone(), move |event| {
                    if let Some(desktop) = node_owner.upgrade() {
                        desktop.follow(event, |view, report| view.node_report = report);
                    }
                }),
                news: Supervisor::new(setup.tsyn, move |event| {
                    if let Some(desktop) = news_owner.upgrade() {
                        if matches!(&event, Event::Report(report) if !matches!(report.status, Status::Linked { .. }))
                        {
                            (desktop.show_requests)(0);
                        }
                        if matches!(&event, Event::Report(report) if !report.status.is_running()) {
                            desktop.leave_the_clipboard();
                        }
                        desktop.follow(event, |view, report| view.news_status = report.status);
                    }
                }),
            }
        });
        desktop.run_programs(&desktop.settings());
        desktop
    }

    pub async fn find_hubs(&self) -> Result<Vec<FoundHub>> {
        find_hubs(&self.tsyn, inherited(env::vars_os())).await
    }

    pub fn settings(&self) -> Settings {
        self.lock().view.settings.clone()
    }

    pub fn linked_hub(&self) -> Result<LinkedHub> {
        let state = self.lock();
        match (&state.view.settings.hub, &state.view.node_report.status) {
            (Some(address), Status::Linked { device, .. }) if !device.is_empty() => Ok(LinkedHub {
                address: address.clone(),
                device: device.clone(),
            }),
            _ => Err(Error::NotLinked),
        }
    }

    pub fn receive_folder(&self) -> Result<String> {
        self.settings()
            .receive_folder
            .filter(|folder| Path::new(folder).is_dir())
            .ok_or(Error::NoReceiveFolder)
    }

    pub fn watch(&self, watcher: Channel<View>) {
        let mut state = self.lock();
        send(&watcher, &state.view);
        state.watcher = Some(watcher);
    }

    pub fn change(&self, edit: impl FnOnce(&mut Settings) -> Result<()>) -> Result<Settings> {
        let mut state = self.lock();
        let mut settings = state.view.settings.clone();
        edit(&mut settings)?;
        if settings != state.view.settings {
            self.file.save(&settings).map_err(Error::Settings)?;
            self.run_programs(&settings);
            if !settings.clipboard {
                self.clipboard.stop();
            }
            state.view.settings = settings.clone();
            tell(&state);
        }
        Ok(settings)
    }

    pub fn set_start_at_login(&self, on: bool) {
        self.show(|view| view.start_at_login = on);
    }

    pub fn set_screens(&self, screens: Vec<System>) {
        if self.lock().view.screens != screens {
            self.show(|view| view.screens = screens);
        }
    }

    pub fn set_update(&self, step: Step) {
        self.show(|view| view.update = step);
    }

    pub async fn rest(&self) -> Obstacle {
        self.node.rest().await
    }

    pub fn say_read(&self, reading: Reading<'_>) {
        match serde_json::to_string(&reading) {
            Ok(line) => self.news.say(line),
            Err(error) => log::warn!("nobody hears that a message was read: {error}"),
        }
    }

    pub fn say_copying(&self, copying: &Copying<'_>) {
        match serde_json::to_string(copying) {
            Ok(line) => self.news.say(line),
            Err(error) => log::warn!("what was copied stays here: {error}"),
        }
    }

    fn heard_from_the_clipboard(&self, told: Told) {
        match told {
            Told::Copied(text) => self.say_copying(&Copying::Copied(&text)),
            Told::Refusal(problem) => self.show(|view| view.clipboard_problem = problem),
        }
    }

    fn share_the_clipboard(&self) {
        let problem = self.clipboard.start();
        self.show(|view| view.clipboard_problem = problem);
        let settings = self.settings();
        if problem.is_some() || settings.clipboard_told_for == settings.hub {
            return;
        }
        let noted = self.change(|settings| {
            settings.clipboard_told_for.clone_from(&settings.hub);
            Ok(())
        });
        if let Err(error) = noted {
            log::warn!("the note about the clipboard will come again: {error}");
        }
        (self.show_message)(Message {
            name: Some("clipboard".into()),
            title: "One clipboard for your devices".into(),
            body: SHARED_FROM_NOW_ON.into(),
            about: None,
        });
    }

    fn leave_the_clipboard(&self) {
        self.clipboard.stop();
        let mut state = self.lock();
        let kept = state.view.kept.take();
        let problem = state.view.clipboard_problem.take();
        if kept.is_some() || problem.is_some() {
            tell(&state);
        }
    }

    pub fn forget_page(&self) {
        self.lock().watcher = None;
    }

    pub async fn end_programs(&self) {
        tokio::join!(self.node.end(), self.news.end());
    }

    pub fn start_programs_again(&self) {
        let state = self.lock();
        self.node.begin_again();
        self.news.begin_again();
        self.run_programs(&state.view.settings);
    }

    fn run_programs(&self, settings: &Settings) {
        self.node.want(Launch::node(settings));
        self.news.want(Launch::news(settings));
    }

    fn follow(&self, event: Event, note: impl FnOnce(&mut View, Report)) {
        match event {
            Event::Report(report) => {
                let is_linked = matches!(report.status, Status::Linked { .. });
                self.show(|view| note(view, report));
                if is_linked {
                    (self.linked)();
                    if (self.start_by_itself)() {
                        self.set_start_at_login(true);
                    }
                }
            }
            Event::News(News::Requests { waiting }) => (self.show_requests)(waiting),
            Event::News(News::Withdrawn { withdraw }) => (self.withdraw_messages)(withdraw),
            Event::News(News::Sharing { sharing }) => {
                if sharing && self.settings().clipboard {
                    self.share_the_clipboard();
                } else {
                    self.leave_the_clipboard();
                }
            }
            Event::News(News::Paste { paste }) => self.clipboard.put(paste),
            Event::News(News::Kept { kept }) => {
                let since = SystemTime::now()
                    .duration_since(UNIX_EPOCH)
                    .unwrap_or_default();
                self.show(|view| {
                    view.kept = Some(Kept {
                        id: kept.id,
                        kind: kept.kind,
                        since: since.as_secs(),
                    });
                });
            }
            Event::News(News::LetGo { let_go }) => self.show(|view| {
                view.kept.take_if(|kept| kept.id == let_go);
            }),
            Event::News(News::Message(message)) => {
                if self.settings().notifications {
                    (self.show_message)(message);
                }
            }
        }
    }

    fn show(&self, edit: impl FnOnce(&mut View)) {
        let mut state = self.lock();
        edit(&mut state.view);
        tell(&state);
    }

    fn lock(&self) -> MutexGuard<'_, State> {
        self.state.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

fn tell(state: &State) {
    if let Some(watcher) = &state.watcher {
        send(watcher, &state.view);
    }
}

fn send(watcher: &Channel<View>, view: &View) {
    if let Err(error) = watcher.send(view.clone()) {
        log::warn!("the page did not get the state of the app: {error}");
    }
}

#[cfg(test)]
mod tests;
