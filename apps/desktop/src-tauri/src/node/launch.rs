use std::{
    collections::BTreeMap,
    ffi::{OsStr, OsString},
    path::Path,
};

use super::rights::Rights;
use crate::settings::Settings;

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Launch {
    command: &'static str,
    hub: String,
    device: Option<String>,
    rights: Option<Rights>,
    receive_folder: Option<String>,
    #[cfg(test)]
    home: Option<String>,
}

impl Launch {
    pub fn node(settings: &Settings) -> Option<Self> {
        let hub = settings.hub.clone().filter(|_| settings.node)?;
        let device = agreed_device(settings);
        let rights = Rights::of(settings, device.is_some());
        Some(Self::new("node", hub, device, Some(rights)))
    }

    pub fn news(settings: &Settings) -> Option<Self> {
        let hub = settings.hub.clone().filter(|_| settings.notifications)?;
        let device = agreed_device(settings);
        let receive_folder = settings
            .receive_folder
            .clone()
            .filter(|_| settings.node && device.is_some());
        Some(Self {
            receive_folder,
            ..Self::new("news", hub, device, None)
        })
    }

    fn new(
        command: &'static str,
        hub: String,
        device: Option<String>,
        rights: Option<Rights>,
    ) -> Self {
        Self {
            command,
            hub,
            device,
            rights,
            receive_folder: None,
            #[cfg(test)]
            home: None,
        }
    }

    #[cfg(test)]
    pub fn at_home_in(mut self, folder: &Path) -> Self {
        self.home = Some(folder.to_string_lossy().into_owned());
        self
    }

    pub fn command(&self) -> &'static str {
        self.command
    }

    pub fn change_to(&self, next: &Self, app: Option<&Path>) -> Option<String> {
        let rights = next.rights.as_ref()?;
        let same_program = self.rights.is_some() && self.hub == next.hub;
        let another_device =
            self.device.is_some() && next.device.is_some() && self.device != next.device;
        if !same_program || another_device {
            return None;
        }
        rights.as_change(next.device.as_deref(), app)
    }

    pub fn environment(
        &self,
        inherited: impl IntoIterator<Item = (OsString, OsString)>,
        app: Option<&Path>,
    ) -> BTreeMap<OsString, OsString> {
        let mut environment = self::inherited(inherited);
        let mut set = |name: &str, value: OsString| environment.insert(name.into(), value);
        set("TSYN_HUB_URL", self.hub.as_str().into());
        set("TSYN_NODE_STOP_WITH_INPUT", "true".into());
        set("TSYN_LOG_LEVEL", "info".into());
        if let Some(device) = &self.device {
            set("TSYN_HUB_DEVICE", device.into());
        }
        if let Some(folder) = &self.receive_folder {
            set("TSYN_RECEIVE_DIR", folder.into());
        }
        for (name, value) in self.rights.iter().flat_map(|rights| rights.variables(app)) {
            set(name, value);
        }
        #[cfg(test)]
        for name in ["HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA"] {
            if let Some(home) = &self.home {
                set(name, home.into());
            }
        }
        environment
    }
}

fn agreed_device(settings: &Settings) -> Option<String> {
    let receives = settings.receive_folder.is_some();
    settings
        .hub_device
        .clone()
        .filter(|_| settings.terminal || settings.agent || settings.mirror || receives)
}

pub fn inherited(
    environment: impl IntoIterator<Item = (OsString, OsString)>,
) -> BTreeMap<OsString, OsString> {
    environment
        .into_iter()
        .filter(|(name, _)| !belongs_to_tsyn(name))
        .collect()
}

fn belongs_to_tsyn(name: &OsStr) -> bool {
    name.to_string_lossy()
        .to_ascii_uppercase()
        .starts_with("TSYN_")
}

#[cfg(test)]
mod tests {
    use super::*;

    fn settings() -> Settings {
        Settings {
            hub: Some("http://hub.test:7420".into()),
            hub_device: Some("nHUB1CNTRL".into()),
            ..Settings::default()
        }
    }

    fn value(environment: &BTreeMap<OsString, OsString>, name: &str) -> Option<String> {
        environment
            .get(OsStr::new(name))
            .map(|value| value.to_string_lossy().into_owned())
    }

    #[test]
    fn the_node_runs_only_with_a_hub_and_the_switch_on() {
        assert_eq!(Launch::node(&Settings::default()), None);
        assert_eq!(
            Launch::node(&Settings {
                node: false,
                ..settings()
            }),
            None
        );
        assert!(Launch::node(&settings()).is_some());
    }

    #[test]
    fn news_come_without_the_node_and_need_only_the_hub() {
        let silent = Settings {
            notifications: false,
            ..settings()
        };
        assert_eq!(Launch::news(&Settings::default()), None);
        assert_eq!(Launch::news(&silent), None);
        let everything_else_changed = Settings {
            node: false,
            agent_folders: vec!["/work/one".into()],
            tray: false,
            ..settings()
        };
        let launch = Launch::news(&settings()).unwrap();
        assert_eq!(launch.command(), "news");
        assert_eq!(Launch::news(&everything_else_changed), Some(launch.clone()));
        let names: Vec<_> = launch
            .environment(
                [("TSYN_HUB_DEVICE".into(), "nOTHER9CNTRL".into())],
                Some(Path::new("/apps/tsynapse")),
            )
            .into_keys()
            .filter(|name| belongs_to_tsyn(name))
            .collect();
        assert_eq!(
            names,
            [
                "TSYN_HUB_URL",
                "TSYN_LOG_LEVEL",
                "TSYN_NODE_STOP_WITH_INPUT"
            ]
        );
    }

    #[test]
    fn the_news_leave_files_to_a_node_that_receives_them() {
        let receives = |settings: &Settings| {
            let environment = Launch::news(settings).unwrap().environment([], None);
            environment.contains_key(OsStr::new("TSYN_RECEIVE_DIR"))
        };
        let on = Settings {
            node: true,
            hub_device: Some("nHUB1CNTRL".into()),
            receive_folder: Some("/work/received".into()),
            ..settings()
        };
        assert!(receives(&on));
        for off in [
            Settings {
                node: false,
                ..on.clone()
            },
            Settings {
                hub_device: None,
                ..on.clone()
            },
            Settings {
                receive_folder: None,
                ..on.clone()
            },
        ] {
            assert!(!receives(&off));
        }
    }

    #[test]
    fn a_second_right_for_the_same_hub_does_not_start_the_news_again() {
        let one = Settings {
            terminal: true,
            ..settings()
        };
        let two = Settings {
            mirror: true,
            ..one.clone()
        };
        assert_eq!(Launch::news(&one), Launch::news(&two));
    }

    #[test]
    fn a_shell_and_agents_are_only_asked_for_when_they_are_on() {
        let capabilities = |settings: Settings| {
            let environment = Launch::node(&settings).unwrap().environment([], None);
            (
                value(&environment, "TSYN_NODE_CAPABILITIES").unwrap(),
                value(&environment, "TSYN_AGENT_ROOTS"),
            )
        };
        assert_eq!(
            capabilities(settings()),
            ("battery,wake,adb".into(), None),
            "the defaults"
        );
        let folders = vec!["/work/one".to_owned(), "/work/two".to_owned()];
        assert_eq!(
            capabilities(Settings {
                agent_folders: folders.clone(),
                terminal: true,
                ..settings()
            }),
            ("battery,wake,adb,terminal".into(), None)
        );
        assert_eq!(
            capabilities(Settings {
                agent: true,
                agent_folders: folders,
                ..settings()
            }),
            (
                "battery,wake,adb,agent".into(),
                Some("/work/one,/work/two".into())
            )
        );
        assert_eq!(
            capabilities(Settings {
                agent: true,
                ..settings()
            }),
            ("battery,wake,adb".into(), None),
            "an agent without a folder"
        );
        assert_eq!(
            capabilities(Settings {
                agent: true,
                agent_folders: vec!["/work/one".into()],
                terminal: true,
                hub_device: None,
                ..settings()
            }),
            ("battery,wake,adb".into(), None),
            "nobody knows which hub was agreed to"
        );
    }

    #[test]
    fn a_computer_is_only_turned_off_from_elsewhere_when_that_is_on() {
        let capabilities = |power| {
            let launch = Launch::node(&Settings {
                power,
                ..settings()
            });
            value(
                &launch.unwrap().environment([], None),
                "TSYN_NODE_CAPABILITIES",
            )
        };
        assert_eq!(capabilities(false).as_deref(), Some("battery,wake,adb"));
        assert_eq!(
            capabilities(true).as_deref(),
            Some("battery,wake,adb,power")
        );
    }

    #[test]
    fn the_node_is_told_when_the_computer_may_sleep() {
        let told = |stay_awake| {
            let launch = Launch::node(&Settings {
                stay_awake,
                ..settings()
            });
            value(
                &launch.unwrap().environment([], None),
                "TSYN_NODE_STAY_AWAKE",
            )
        };
        assert_eq!(told(true), None);
        assert_eq!(told(false).as_deref(), Some("false"));
    }

    #[test]
    fn files_are_only_received_into_a_chosen_folder() {
        let folder = |settings: Settings| {
            let environment = Launch::node(&settings).unwrap().environment([], None);
            (
                value(&environment, "TSYN_NODE_CAPABILITIES").unwrap(),
                value(&environment, "TSYN_RECEIVE_DIR"),
            )
        };
        let on = Settings {
            receive_folder: Some("/work/in, out".into()),
            ..settings()
        };
        assert_eq!(folder(settings()), ("battery,wake,adb".into(), None));
        assert_eq!(
            folder(on.clone()),
            (
                "battery,wake,adb,files".into(),
                Some("/work/in, out".into())
            )
        );
        assert_eq!(
            folder(Settings {
                hub_device: None,
                ..on
            }),
            ("battery,wake,adb".into(), None),
            "nobody knows which hub was agreed to"
        );
    }

    #[test]
    fn a_right_is_only_for_the_hub_that_was_agreed_to() {
        let device = |launch: Option<Launch>| {
            let environment = launch.unwrap().environment([], None);
            value(&environment, "TSYN_HUB_DEVICE")
        };
        let off = settings();
        for settings in [
            Settings {
                terminal: true,
                ..off.clone()
            },
            Settings {
                agent: true,
                ..off.clone()
            },
            Settings {
                mirror: true,
                ..off.clone()
            },
            Settings {
                receive_folder: Some("/work/received".into()),
                ..off.clone()
            },
        ] {
            let agreed = Some("nHUB1CNTRL");
            assert_eq!(device(Launch::news(&settings)).as_deref(), agreed);
            assert_eq!(device(Launch::node(&settings)).as_deref(), agreed);
        }
        assert_eq!(device(Launch::news(&off)), None);
        assert_eq!(device(Launch::node(&off)), None);
    }

    #[test]
    fn notifications_are_only_read_when_that_is_on() {
        let app = Path::new("/apps/tsynapse");
        let read = |settings: Settings| {
            let environment = Launch::node(&settings).unwrap().environment([], Some(app));
            (
                value(&environment, "TSYN_NODE_CAPABILITIES").unwrap(),
                value(&environment, "TSYN_NOTIFICATION_READER"),
            )
        };
        let on = Settings {
            mirror: true,
            ..settings()
        };
        assert_eq!(read(settings()), ("battery,wake,adb".into(), None));
        assert_eq!(
            read(on.clone()),
            (
                "battery,wake,adb,notifications".into(),
                Some("/apps/tsynapse".into())
            )
        );
        assert_eq!(
            read(Settings {
                hub_device: None,
                ..on
            }),
            ("battery,wake,adb".into(), None),
            "nobody knows which hub was agreed to"
        );
    }

    #[test]
    fn a_running_node_hears_everything_that_can_change() {
        let running = Launch::node(&settings()).unwrap();
        let next = Launch::node(&Settings {
            agent: true,
            agent_folders: vec!["/work/one, two".into()],
            mirror: true,
            receive_folder: Some("/work/in".into()),
            stay_awake: false,
            ..settings()
        })
        .unwrap();
        let change = running
            .change_to(&next, Some(Path::new("/apps/tsynapse")))
            .unwrap();
        assert_eq!(
            serde_json::from_str::<serde_json::Value>(&change).unwrap(),
            serde_json::json!({
                "capabilities": ["battery", "wake", "adb", "files", "agent", "notifications"],
                "agentRoots": ["/work/one, two"],
                "receiveDir": "/work/in",
                "hubDevice": "nHUB1CNTRL",
                "notificationReader": "/apps/tsynapse",
                "stayAwake": false,
            })
        );
        assert!(!change.contains('\n'));
        assert!(next.change_to(&running, None).is_some(), "all of it off");
    }

    #[test]
    fn another_hub_needs_another_node() {
        let on = Settings {
            terminal: true,
            ..settings()
        };
        let running = Launch::node(&on).unwrap();
        for other in [
            Settings {
                hub: Some("http://other.test".into()),
                ..on.clone()
            },
            Settings {
                hub_device: Some("nOTHER9CNTRL".into()),
                ..on.clone()
            },
        ] {
            let next = Launch::node(&other).unwrap();
            assert_eq!(running.change_to(&next, None), None);
        }
        let news = Launch::news(&on).unwrap();
        assert_eq!(news.change_to(&news, None), None, "news take no changes");
    }

    #[test]
    fn the_environment_of_the_app_cannot_turn_a_shell_on() {
        let inherited = [
            ("TSYN_NODE_CAPABILITIES", "terminal,agent,notifications"),
            ("TSYN_NOTIFICATION_READER", "/tmp/other"),
            ("TSYN_AGENT_ROOTS", "/"),
            ("TSYN_RECEIVE_DIR", "/"),
            ("TSYN_HUB_DEVICE", "nOTHER9CNTRL"),
            ("tsyn_node_shell", "/tmp/other"),
            ("HOME", "/home/someone"),
            ("PATH", "/usr/bin:/bin"),
        ]
        .map(|(name, value)| (name.into(), value.into()));
        let environment = Launch::node(&settings())
            .unwrap()
            .environment(inherited, None);
        assert_eq!(
            value(&environment, "TSYN_NODE_CAPABILITIES").as_deref(),
            Some("battery,wake,adb")
        );
        assert_eq!(value(&environment, "TSYN_AGENT_ROOTS"), None);
        assert_eq!(value(&environment, "TSYN_RECEIVE_DIR"), None);
        assert_eq!(value(&environment, "TSYN_HUB_DEVICE"), None);
        assert_eq!(value(&environment, "TSYN_NOTIFICATION_READER"), None);
        assert_eq!(value(&environment, "tsyn_node_shell"), None);
        assert_eq!(
            value(&environment, "HOME").as_deref(),
            Some("/home/someone")
        );
        assert_eq!(
            value(&environment, "PATH").as_deref(),
            Some("/usr/bin:/bin")
        );
        assert_eq!(
            value(&environment, "TSYN_NODE_STOP_WITH_INPUT").as_deref(),
            Some("true")
        );
    }
}
