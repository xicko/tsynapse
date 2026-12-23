use std::{
    collections::BTreeMap,
    env,
    ffi::{OsStr, OsString},
    path::{Path, PathBuf},
};

use crate::settings::Settings;

const NOTIFICATIONS: &str = "notifications";
const TOOLS: [&str; 2] = ["/opt/homebrew/bin", "/usr/local/bin"];
const TOOLS_AT_HOME: [&str; 4] = [
    ".local/bin",
    "Library/Android/sdk/platform-tools",
    "Android/Sdk/platform-tools",
    "AppData/Local/Android/Sdk/platform-tools",
];

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Launch {
    hub: String,
    hub_device: Option<String>,
    capabilities: Vec<&'static str>,
    agent_folders: Vec<String>,
}

impl Launch {
    pub fn plan(settings: &Settings) -> Option<Self> {
        let hub = settings.hub.clone().filter(|_| settings.node)?;
        let mut capabilities = vec!["battery", "wake", "adb"];
        let mut agent_folders = Vec::new();
        let hub_device = settings
            .hub_device
            .clone()
            .filter(|_| settings.terminal || settings.agent || settings.mirror);
        let agreed = hub_device.is_some();
        if agreed && settings.terminal {
            capabilities.push("terminal");
        }
        if agreed && settings.agent && !settings.agent_folders.is_empty() {
            capabilities.push("agent");
            agent_folders.clone_from(&settings.agent_folders);
        }
        if agreed && settings.mirror {
            capabilities.push(NOTIFICATIONS);
        }
        Some(Self {
            hub,
            hub_device,
            capabilities,
            agent_folders,
        })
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
        let mut set = |name: &str, value: String| environment.insert(name.into(), value.into());
        set("TSYN_HUB_URL", self.hub.clone());
        set("TSYN_NODE_CAPABILITIES", self.capabilities.join(","));
        set("TSYN_NODE_STOP_WITH_INPUT", "true".into());
        set("TSYN_LOG_LEVEL", "info".into());
        if let Some(device) = &self.hub_device {
            set("TSYN_HUB_DEVICE", device.clone());
        }
        if !self.agent_folders.is_empty() {
            set("TSYN_AGENT_ROOTS", self.agent_folders.join(","));
        }
        if let Some(app) = app.filter(|_| self.capabilities.contains(&NOTIFICATIONS)) {
            environment.insert("TSYN_NOTIFICATION_READER".into(), app.into());
        }
        environment
    }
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
        assert_eq!(Launch::plan(&Settings::default()), None);
        assert_eq!(
            Launch::plan(&Settings {
                node: false,
                ..settings()
            }),
            None
        );
        assert!(Launch::plan(&settings()).is_some());
    }

    #[test]
    fn a_shell_and_agents_are_only_asked_for_when_they_are_on() {
        let capabilities = |settings: Settings| {
            let environment = Launch::plan(&settings).unwrap().environment([], None, None);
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
    fn a_right_is_only_for_the_hub_that_was_agreed_to() {
        let device = |settings: Settings| {
            let environment = Launch::plan(&settings).unwrap().environment([], None, None);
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
        ] {
            assert_eq!(device(settings).as_deref(), Some("nHUB1CNTRL"));
        }
        assert_eq!(device(off), None);
    }

    #[test]
    fn notifications_are_only_read_when_that_is_on() {
        let app = Path::new("/apps/tsynapse");
        let read = |settings: Settings| {
            let environment = Launch::plan(&settings)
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
            ("TSYN_HUB_DEVICE", "nOTHER9CNTRL"),
            ("tsyn_node_shell", "/tmp/other"),
            ("HOME", "/home/someone"),
        ]
        .map(|(name, value)| (name.into(), value.into()));
        let environment = Launch::plan(&settings())
            .unwrap()
            .environment(inherited, None, None);
        assert_eq!(
            value(&environment, "TSYN_NODE_CAPABILITIES").as_deref(),
            Some("battery,wake,adb")
        );
        assert_eq!(value(&environment, "TSYN_AGENT_ROOTS"), None);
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
                Launch::plan(&settings())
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
