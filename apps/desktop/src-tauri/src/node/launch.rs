use std::{
    collections::BTreeMap,
    env,
    ffi::{OsStr, OsString},
    path::{Path, PathBuf},
};

use crate::settings::Settings;

const TOOLS: [&str; 2] = ["/opt/homebrew/bin", "/usr/local/bin"];
const TOOLS_AT_HOME: [&str; 4] = [
    ".local/bin",
    "Library/Android/sdk/platform-tools",
    "Android/Sdk/platform-tools",
    "AppData/Local/Android/Sdk/platform-tools",
];

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Launch {
    command: &'static str,
    variables: Vec<(&'static str, String)>,
    reads_notifications: bool,
}

impl Launch {
    pub fn node(settings: &Settings) -> Option<Self> {
        let hub = settings.hub.clone().filter(|_| settings.node)?;
        let mut capabilities = vec!["battery", "wake", "adb"];
        let mut variables = Vec::new();
        let mut reads_notifications = false;
        if let Some(device) = agreed_device(settings) {
            if let Some(folder) = &settings.receive_folder {
                capabilities.push("files");
                variables.push(("TSYN_RECEIVE_DIR", folder.clone()));
            }
            if settings.terminal {
                capabilities.push("terminal");
            }
            if settings.agent && !settings.agent_folders.is_empty() {
                capabilities.push("agent");
                variables.push(("TSYN_AGENT_ROOTS", settings.agent_folders.join(",")));
            }
            if settings.mirror {
                capabilities.push("notifications");
                reads_notifications = true;
            }
            variables.push(("TSYN_HUB_DEVICE", device));
        }
        variables.push(("TSYN_NODE_CAPABILITIES", capabilities.join(",")));
        if !settings.stay_awake {
            variables.push(("TSYN_NODE_STAY_AWAKE", "false".into()));
        }
        Some(Self {
            reads_notifications,
            ..Self::new("node", hub, variables)
        })
    }

    pub fn news(settings: &Settings) -> Option<Self> {
        let hub = settings.hub.clone().filter(|_| settings.notifications)?;
        let device = agreed_device(settings).map(|device| ("TSYN_HUB_DEVICE", device));
        Some(Self::new("news", hub, device.into_iter().collect()))
    }

    fn new(command: &'static str, hub: String, mut variables: Vec<(&'static str, String)>) -> Self {
        variables.extend([
            ("TSYN_HUB_URL", hub),
            ("TSYN_NODE_STOP_WITH_INPUT", "true".into()),
            ("TSYN_LOG_LEVEL", "info".into()),
        ]);
        Self {
            command,
            variables,
            reads_notifications: false,
        }
    }

    #[cfg(test)]
    pub fn at_home_in(mut self, folder: &Path) -> Self {
        let folder = folder.to_string_lossy();
        for name in ["HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA"] {
            self.variables.push((name, folder.to_string()));
        }
        self
    }

    pub fn command(&self) -> &'static str {
        self.command
    }

    pub fn environment(
        &self,
        inherited: impl IntoIterator<Item = (OsString, OsString)>,
        home: Option<&Path>,
        app: Option<&Path>,
    ) -> BTreeMap<OsString, OsString> {
        let mut environment: BTreeMap<_, _> = inherited
            .into_iter()
            .filter(|(name, _)| !belongs_to_tsyn(name))
            .collect();
        let path = search_path(&environment, home);
        environment.insert(path_name(&environment), path);
        for (name, value) in &self.variables {
            environment.insert(name.into(), value.into());
        }
        if let Some(app) = app.filter(|_| self.reads_notifications) {
            environment.insert("TSYN_NOTIFICATION_READER".into(), app.into());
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

fn belongs_to_tsyn(name: &OsStr) -> bool {
    name.to_string_lossy()
        .to_ascii_uppercase()
        .starts_with("TSYN_")
}

fn path_name(environment: &BTreeMap<OsString, OsString>) -> OsString {
    environment
        .keys()
        .find(|name| name.eq_ignore_ascii_case("PATH"))
        .cloned()
        .unwrap_or_else(|| "PATH".into())
}

fn search_path(environment: &BTreeMap<OsString, OsString>, home: Option<&Path>) -> OsString {
    let inherited = environment.get(&path_name(environment));
    let mut folders: Vec<PathBuf> = inherited
        .map(|path| env::split_paths(path).collect())
        .unwrap_or_default();
    let mut add = |folder: PathBuf| {
        if folder.is_absolute() && folder.is_dir() && !folders.contains(&folder) {
            folders.push(folder);
        }
    };
    for variable in ["ANDROID_HOME", "ANDROID_SDK_ROOT"] {
        if let Some(sdk) = environment.get(OsStr::new(variable)) {
            add(Path::new(sdk).join("platform-tools"));
        }
    }
    if let Some(home) = home {
        for folder in TOOLS_AT_HOME {
            add(home.join(folder));
        }
    }
    for folder in TOOLS {
        add(folder.into());
    }
    env::join_paths(folders).unwrap_or_else(|_| inherited.cloned().unwrap_or_default())
}

#[cfg(test)]
mod tests {
    use std::fs;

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
                None,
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
            let environment = Launch::node(&settings).unwrap().environment([], None, None);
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
    fn the_node_is_told_when_the_computer_may_sleep() {
        let told = |stay_awake| {
            let launch = Launch::node(&Settings {
                stay_awake,
                ..settings()
            });
            value(
                &launch.unwrap().environment([], None, None),
                "TSYN_NODE_STAY_AWAKE",
            )
        };
        assert_eq!(told(true), None);
        assert_eq!(told(false).as_deref(), Some("false"));
    }

    #[test]
    fn files_are_only_received_into_a_chosen_folder() {
        let folder = |settings: Settings| {
            let environment = Launch::node(&settings).unwrap().environment([], None, None);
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
            let environment = launch.unwrap().environment([], None, None);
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
            let environment = Launch::node(&settings)
                .unwrap()
                .environment([], None, Some(app));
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
    fn the_environment_of_the_app_cannot_turn_a_shell_on() {
        let inherited = [
            ("TSYN_NODE_CAPABILITIES", "terminal,agent,notifications"),
            ("TSYN_NOTIFICATION_READER", "/tmp/other"),
            ("TSYN_AGENT_ROOTS", "/"),
            ("TSYN_RECEIVE_DIR", "/"),
            ("TSYN_HUB_DEVICE", "nOTHER9CNTRL"),
            ("tsyn_node_shell", "/tmp/other"),
            ("HOME", "/home/someone"),
        ]
        .map(|(name, value)| (name.into(), value.into()));
        let environment = Launch::node(&settings())
            .unwrap()
            .environment(inherited, None, None);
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
            value(&environment, "TSYN_NODE_STOP_WITH_INPUT").as_deref(),
            Some("true")
        );
    }

    #[test]
    fn tools_outside_the_path_of_a_desktop_app_are_found() {
        let home = tempfile::tempdir().unwrap();
        let tools = home.path().join("Library/Android/sdk/platform-tools");
        fs::create_dir_all(&tools).unwrap();
        let sdk = home.path().join("sdk");
        fs::create_dir_all(sdk.join("platform-tools")).unwrap();
        let system = env::temp_dir();
        for name in ["PATH", "Path"] {
            let inherited = [(name, &system), ("ANDROID_HOME", &sdk)]
                .map(|(name, value)| (name.into(), value.into()));
            let environment =
                Launch::node(&settings())
                    .unwrap()
                    .environment(inherited, Some(home.path()), None);
            let paths: Vec<_> = environment
                .iter()
                .filter(|(name, _)| name.eq_ignore_ascii_case("PATH"))
                .collect();
            assert_eq!(paths.len(), 1);
            assert_eq!(paths[0].0, name);
            let folders: Vec<_> = env::split_paths(paths[0].1).collect();
            assert_eq!(folders[0], system);
            assert!(folders.contains(&sdk.join("platform-tools")));
            assert!(folders.contains(&tools));
            assert!(!folders.contains(&home.path().join("Android/Sdk/platform-tools")));
        }
    }
}
