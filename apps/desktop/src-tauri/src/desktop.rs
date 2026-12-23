use std::{
    path::PathBuf,
    sync::{Arc, Mutex, MutexGuard, PoisonError, Weak},
};

use serde::Serialize;
use tauri::ipc::Channel;

use crate::{
    error::{Error, Result},
    node::{Launch, Report, Status, Supervisor},
    settings::{Settings, SettingsFile},
};

#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct View {
    #[serde(flatten)]
    settings: Settings,
    node_report: Report,
    start_at_login: bool,
    updates: bool,
    system: &'static str,
    version: String,
}

struct State {
    view: View,
    watcher: Option<Channel<View>>,
}

pub struct Desktop {
    file: SettingsFile,
    state: Mutex<State>,
    node: Supervisor,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct LinkedHub {
    pub address: String,
    pub device: String,
}

pub struct Setup {
    pub file: SettingsFile,
    pub node: PathBuf,
    pub home: Option<PathBuf>,
    pub start_at_login: bool,
    pub updates: bool,
    pub system: &'static str,
    pub version: String,
}

impl Desktop {
    pub fn start(setup: Setup) -> Arc<Self> {
        let settings = setup.file.load();
        let launch = Launch::plan(&settings);
        let desktop = Arc::new_cyclic(|this: &Weak<Self>| {
            let this = this.clone();
            Self {
                file: setup.file,
                state: Mutex::new(State {
                    view: View {
                        settings,
                        node_report: Report::default(),
                        start_at_login: setup.start_at_login,
                        updates: setup.updates,
                        system: setup.system,
                        version: setup.version,
                    },
                    watcher: None,
                }),
                node: Supervisor::new(setup.node, setup.home, move |report| {
                    if let Some(desktop) = this.upgrade() {
                        desktop.show(|view| view.node_report = report);
                    }
                }),
            }
        });
        desktop.node.want(launch);
        desktop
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
            self.node.want(Launch::plan(&settings));
            state.view.settings = settings.clone();
            tell(&state);
        }
        Ok(settings)
    }

    pub fn set_start_at_login(&self, on: bool) {
        self.show(|view| view.start_at_login = on);
    }

    pub async fn end_node(&self) {
        self.node.end().await;
    }

    pub fn start_node_again(&self) {
        let state = self.lock();
        self.node.begin_again();
        self.node.want(Launch::plan(&state.view.settings));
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
mod tests {
    use std::{
        fs,
        path::Path,
        sync::mpsc::{Receiver, channel},
        time::Duration,
    };

    use serde_json::Value;
    use tauri::{async_runtime::block_on, ipc::InvokeResponseBody};

    use super::*;

    const PAGE_STATE: &str = include_str!("../../../mobile/src/testing/desktop-state.json");

    fn start(folder: &Path) -> Arc<Desktop> {
        Desktop::start(Setup {
            file: SettingsFile::new(&folder.join("config")),
            node: folder.join("tsyn"),
            home: None,
            start_at_login: false,
            updates: false,
            system: "linux",
            version: "1.2.3".into(),
        })
    }

    fn watch(desktop: &Desktop) -> Receiver<Value> {
        let (sender, views) = channel();
        desktop.watch(Channel::new(move |body| {
            if let InvokeResponseBody::Json(text) = body {
                let _ = sender.send(serde_json::from_str(&text)?);
            }
            Ok(())
        }));
        views
    }

    fn until(views: &Receiver<Value>, wanted: impl Fn(&Value) -> bool) -> Value {
        loop {
            let view = views.recv_timeout(Duration::from_secs(10)).unwrap();
            if wanted(&view) {
                return view;
            }
        }
    }

    #[test]
    fn the_page_gets_the_state_at_once_and_then_every_change() {
        let folder = tempfile::tempdir().unwrap();
        let desktop = start(folder.path());
        let views = watch(&desktop);
        let known_to_the_page: Value = serde_json::from_str(PAGE_STATE).unwrap();
        assert_eq!(views.recv().unwrap(), known_to_the_page);
        desktop
            .change(|settings| {
                settings.use_hub(Some("http://hub.test".into()));
                Ok(())
            })
            .unwrap();
        let stopped = until(&views, |view| {
            view["nodeReport"]["status"]["state"] == "stopped"
        });
        assert_eq!(stopped["hub"], "http://hub.test");
        assert_eq!(stopped["nodeReport"]["status"]["retrySeconds"], 1);
        desktop.set_start_at_login(true);
        until(&views, |view| view["startAtLogin"] == true);
        block_on(desktop.end_node());
    }

    #[test]
    fn a_page_that_loads_again_replaces_the_old_one() {
        let folder = tempfile::tempdir().unwrap();
        let desktop = start(folder.path());
        let old = watch(&desktop);
        let new = watch(&desktop);
        desktop.set_start_at_login(true);
        until(&new, |view| view["startAtLogin"] == true);
        assert!(old.iter().all(|view| view["startAtLogin"] == false));
    }

    #[test]
    fn a_change_that_is_refused_or_cannot_be_saved_changes_nothing() {
        let folder = tempfile::tempdir().unwrap();
        let desktop = start(folder.path());
        let refused = desktop.change(|settings| {
            settings.terminal = true;
            Err(Error::NoAgentFolder)
        });
        assert!(refused.is_err());
        assert!(!desktop.settings().terminal);
        fs::write(folder.path().join("config"), "in the way").unwrap();
        let unsaved = desktop.change(|settings| {
            settings.terminal = true;
            Ok(())
        });
        assert!(matches!(unsaved, Err(Error::Settings(_))));
        assert!(!desktop.settings().terminal);
    }

    #[test]
    fn a_hub_can_only_be_agreed_to_while_it_is_connected() {
        let folder = tempfile::tempdir().unwrap();
        let desktop = start(folder.path());
        let status = |device: &str| Report {
            status: Status::Linked {
                device: device.into(),
                capabilities: Vec::new(),
            },
            missing: Vec::new(),
        };
        desktop.show(|view| view.node_report = status("nHUB1CNTRL"));
        assert!(matches!(desktop.linked_hub(), Err(Error::NotLinked)));
        desktop.show(|view| view.settings.hub = Some("http://hub.test".into()));
        let hub = LinkedHub {
            address: "http://hub.test".into(),
            device: "nHUB1CNTRL".into(),
        };
        assert_eq!(desktop.linked_hub().unwrap(), hub);
        for report in [status(""), Report::default()] {
            desktop.show(|view| view.node_report = report);
            assert!(matches!(desktop.linked_hub(), Err(Error::NotLinked)));
        }
    }

    #[test]
    fn an_update_that_failed_brings_the_node_back() {
        let folder = tempfile::tempdir().unwrap();
        let desktop = start(folder.path());
        desktop
            .change(|settings| {
                settings.use_hub(Some("http://hub.test".into()));
                Ok(())
            })
            .unwrap();
        block_on(desktop.end_node());
        let views = watch(&desktop);
        views.recv().unwrap();
        desktop.start_node_again();
        until(&views, |view| {
            view["nodeReport"]["status"]["state"] == "starting"
        });
        block_on(desktop.end_node());
    }

    #[test]
    fn the_node_starts_again_with_the_app() {
        let folder = tempfile::tempdir().unwrap();
        let first = start(folder.path());
        first
            .change(|settings| {
                settings.use_hub(Some("http://hub.test".into()));
                Ok(())
            })
            .unwrap();
        block_on(first.end_node());
        let second = start(folder.path());
        let views = watch(&second);
        until(&views, |view| {
            view["nodeReport"]["status"]["state"] == "stopped"
        });
        block_on(second.end_node());
    }
}
