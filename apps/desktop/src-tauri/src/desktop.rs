use std::{
    collections::HashMap,
    env,
    path::{Path, PathBuf},
    sync::{Arc, Mutex, MutexGuard, PoisonError, Weak},
    time::{SystemTime, UNIX_EPOCH},
};

use base64::prelude::{BASE64_STANDARD, Engine as _};
use serde::Serialize;
use tauri::ipc::Channel;

use crate::{
    clipboard::{Clipboard, Item, Open, Told},
    error::{Error, Result},
    node::{
        Copying, Event, FoundHub, Launch, Message, News, Obstacle, Reading, Report, Status,
        Supervisor, find_hubs, inherited,
    },
    panel::{Opening, Part, shortcut::Problems},
    screen::System,
    settings::{Allowed, PanelChoices, Settings, SettingsFile},
    update::Step,
};

const ANOTHER_HUB: &str = "The hub of this computer changed";
struct Beginning {
    name: &'static str,
    title: &'static str,
    body: &'static str,
}

const TEXTS_BEGIN: Beginning = Beginning {
    name: "clipboard",
    title: "One clipboard for your devices",
    body: "What you copy on this computer now goes to your other devices, and what you copy there comes here. What looks like a password stays here. You can turn it off in the settings of this app.",
};
const PICTURES_BEGIN: Beginning = Beginning {
    name: "clipboard-pictures",
    title: "Pictures go along by themselves",
    body: "Screenshots and other pictures that you copy on this computer now go to your other devices, too. Nothing looks for a password in them. You can turn it off on the page Copied.",
};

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
    ignores_next_copy: bool,
    shortcut_problems: Problems,
    panel_opening: Opening,
    can_paste: bool,
    pastes_now: bool,
    requests_waiting: usize,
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
    watchers: HashMap<String, Channel<View>>,
    is_shared: Option<bool>,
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
    keys_changed: Box<dyn Fn() + Send + Sync>,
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
    pub can_paste: bool,
    pub start_by_itself: Box<dyn Fn() -> bool + Send + Sync>,
    pub linked: Box<dyn Fn() + Send + Sync>,
    pub keys_changed: Box<dyn Fn() + Send + Sync>,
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
                        ignores_next_copy: false,
                        shortcut_problems: Problems::default(),
                        panel_opening: Opening::default(),
                        can_paste: setup.can_paste,
                        pastes_now: false,
                        requests_waiting: 0,
                        start_at_login: setup.start_at_login,
                        updates: setup.updates,
                        system: setup.system,
                        screens: setup.screens,
                        version: setup.version,
                        release: setup.release,
                        update: Step::default(),
                    },
                    watchers: HashMap::new(),
                    is_shared: None,
                }),
                show_message: setup.show_message,
                withdraw_messages: setup.withdraw_messages,
                show_requests: setup.show_requests,
                start_by_itself: setup.start_by_itself,
                linked: setup.linked,
                keys_changed: setup.keys_changed,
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
                            desktop.count_requests(0);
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
        named_by(&state.view.node_report.status, &state.view.settings)
    }

    pub fn hub_for_notifications(&self) -> Result<LinkedHub> {
        let state = self.lock();
        let view = &state.view;
        match (&view.node_report.status, &view.news_status) {
            (Status::Elsewhere { .. }, Status::Off) => Err(Error::NoNews),
            (Status::Elsewhere { .. }, news) => named_by(news, &view.settings),
            (node, _) => named_by(node, &view.settings),
        }
    }

    pub fn hub_of_the_panel(&self) -> Result<LinkedHub> {
        let state = self.lock();
        let view = &state.view;
        named_by(&view.node_report.status, &view.settings)
            .or_else(|_| named_by(&view.news_status, &view.settings))
    }

    pub fn receive_folder(&self) -> Result<String> {
        self.settings()
            .allowed
            .receive_folder
            .filter(|folder| Path::new(folder).is_dir())
            .ok_or(Error::NoReceiveFolder)
    }

    pub fn watch(&self, page: &str, watcher: Channel<View>) {
        let mut state = self.lock();
        send(&watcher, &state.view);
        state.watchers.insert(page.to_owned(), watcher);
    }

    pub fn change(&self, edit: impl FnOnce(&mut Settings) -> Result<()>) -> Result<Settings> {
        let mut state = self.lock();
        let before = state.view.settings.clone();
        let mut settings = before.clone();
        edit(&mut settings)?;
        if settings == before {
            return Ok(settings);
        }
        self.file.save(&settings).map_err(Error::Settings)?;
        self.run_programs(&settings);
        if !settings.clipboard {
            self.clipboard.stop();
            state.view.ignores_next_copy = false;
        }
        if settings.hub != before.hub {
            state.is_shared = None;
        }
        state.view.settings = settings.clone();
        tell(&state);
        drop(state);
        if (&settings.hub, &settings.panel) != (&before.hub, &before.panel) {
            (self.keys_changed)();
        }
        Ok(settings)
    }

    pub fn use_hub(&self, hub: Option<String>, others: Vec<String>) -> Result<()> {
        let mut taken = Allowed::default();
        self.change(|settings| {
            taken = settings.use_hub(hub);
            settings.other_addresses = others;
            Ok(())
        })?;
        if let Some(body) = no_longer_offers(&taken.names()) {
            (self.show_message)(Message {
                name: Some("hub".into()),
                title: ANOTHER_HUB.into(),
                body,
                about: None,
            });
        }
        Ok(())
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

    pub async fn could_rest(&self) -> Obstacle {
        self.node.could_rest().await
    }

    pub async fn ends(&self) -> Option<Vec<String>> {
        self.node.ends().await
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
            Told::Copied(Item::Text(text)) => self.say_copying(&Copying::Copied(&text)),
            Told::Copied(Item::Picture(picture)) => {
                self.say_copying(&Copying::Picture(BASE64_STANDARD.encode(picture)));
            }
            Told::Ignored => self.show(|view| view.ignores_next_copy = false),
            Told::Refusal(problem) => self.show(|view| view.clipboard_problem = problem),
        }
    }

    fn share_the_clipboard(&self, with_pictures: bool) {
        let problem = self.clipboard.start(with_pictures);
        self.show(|view| view.clipboard_problem = problem);
        if problem.is_some() {
            return;
        }
        self.say_once(|settings| &mut settings.clipboard_told_for, &TEXTS_BEGIN);
        if with_pictures {
            self.say_once(|settings| &mut settings.pictures_told_for, &PICTURES_BEGIN);
        }
    }

    fn say_once(&self, told_for: fn(&mut Settings) -> &mut Option<String>, beginning: &Beginning) {
        let mut settings = self.settings();
        let hub = settings.hub.clone();
        if *told_for(&mut settings) == hub {
            return;
        }
        let noted = self.change(|settings| {
            *told_for(settings) = hub;
            Ok(())
        });
        if let Err(error) = noted {
            log::warn!("the note about the clipboard will come again: {error}");
        }
        (self.show_message)(Message {
            name: Some(beginning.name.into()),
            title: beginning.title.into(),
            body: beginning.body.into(),
            about: None,
        });
    }

    fn leave_the_clipboard(&self) {
        self.clipboard.stop();
        let mut state = self.lock();
        let kept = state.view.kept.take();
        let problem = state.view.clipboard_problem.take();
        let ignored = std::mem::take(&mut state.view.ignores_next_copy);
        if kept.is_some() || problem.is_some() || ignored {
            tell(&state);
        }
    }

    pub fn take_text(&self, text: String, seconds_left: Option<u64>) -> Result<u64> {
        self.clipboard
            .take(text, seconds_left)
            .map_err(Error::Clipboard)
    }

    pub fn still_has_text(&self, put: u64) -> bool {
        self.clipboard.still_has(put)
    }

    pub fn ignore_next_copy(&self, on: bool) {
        self.clipboard.ignore_next(on);
        self.show(|view| view.ignores_next_copy = on);
    }

    pub fn keys_of_the_panel(&self) -> PanelChoices {
        let state = self.lock();
        let settings = &state.view.settings;
        let has_hub = settings.hub.is_some();
        let was_shared = settings.clipboard_told_for == settings.hub;
        let is_shared = has_hub && state.is_shared.unwrap_or(was_shared);
        let PanelChoices {
            now_shortcut,
            shortcut,
        } = settings.panel.clone();
        PanelChoices {
            now_shortcut: now_shortcut.filter(|_| has_hub),
            shortcut: shortcut.filter(|_| is_shared),
        }
    }

    pub fn part_of_the_panel(&self) -> Part {
        self.lock().view.panel_opening.part
    }

    pub fn open_the_panel_at(&self, part: Part, pastes: bool) {
        self.show(|view| {
            view.panel_opening = view.panel_opening.next(part);
            view.pastes_now = pastes;
        });
    }

    pub fn show_shortcut_problems(&self, problems: Problems) {
        self.show(|view| view.shortcut_problems = problems);
    }

    fn count_requests(&self, waiting: usize) {
        self.show(|view| view.requests_waiting = waiting);
        (self.show_requests)(waiting);
    }

    pub fn forget_page(&self, page: &str) {
        self.lock().watchers.remove(page);
    }

    pub async fn end_programs(&self) {
        self.clipboard.leave_no_secret();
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
            Event::News(News::Requests { waiting }) => self.count_requests(waiting),
            Event::News(News::Withdrawn { withdraw }) => (self.withdraw_messages)(withdraw),
            Event::News(News::Sharing { sharing, pictures }) => {
                self.lock().is_shared = Some(sharing);
                (self.keys_changed)();
                if sharing && self.settings().clipboard {
                    self.share_the_clipboard(pictures);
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

fn named_by(status: &Status, settings: &Settings) -> Result<LinkedHub> {
    match (&settings.hub, status) {
        (Some(address), Status::Linked { device, .. }) if !device.is_empty() => Ok(LinkedHub {
            address: address.clone(),
            device: device.clone(),
        }),
        _ => Err(Error::NotLinked),
    }
}

fn no_longer_offers(names: &[&str]) -> Option<String> {
    let (last, others) = names.split_last()?;
    let list = if others.is_empty() {
        (*last).to_owned()
    } else {
        format!("{} and {last}", others.join(", "))
    };
    Some(format!(
        "It no longer offers {list}, until you allow that again in the settings of this app."
    ))
}

fn tell(state: &State) {
    for watcher in state.watchers.values() {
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
