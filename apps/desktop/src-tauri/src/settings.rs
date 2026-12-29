use std::{
    fs,
    io::{self, Write},
    mem,
    path::{Path, PathBuf},
    time::{SystemTime, UNIX_EPOCH},
};

use serde::{Deserialize, Serialize};
use tauri::Url;

use crate::{
    address::is_page_of_agent,
    panel::Part,
    words::{Language, Rights},
};

const A_DAY: u64 = 24 * 60 * 60;
const SMALLEST_SIZE: u16 = 50;
const USUAL_SIZE: u16 = 100;
const LARGEST_SIZE: u16 = 200;
const COPIED_KEYS: &str = if cfg!(target_os = "macos") {
    "Shift+Cmd+C"
} else {
    "Alt+Shift+C"
};
const NOW_KEYS: Option<&str> = if cfg!(target_os = "macos") {
    Some("Ctrl+Alt+Cmd+T")
} else {
    None
};

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Theme {
    Dark,
    Light,
    #[default]
    #[serde(other)]
    System,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Color {
    Blue,
    Teal,
    Green,
    Orange,
    Pink,
    Violet,
    Graphite,
    #[default]
    #[serde(other)]
    Indigo,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct PutOff {
    release: String,
    until: u64,
}

impl PutOff {
    pub fn new(release: &str, now: SystemTime) -> Self {
        Self {
            release: release.into(),
            until: seconds(now) + A_DAY,
        }
    }

    pub fn holds(&self, release: &str, now: SystemTime) -> bool {
        let left = self.until.saturating_sub(seconds(now));
        self.release == release && (1..=A_DAY).contains(&left)
    }
}

fn seconds(time: SystemTime) -> u64 {
    time.duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_secs()
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct PanelChoices {
    pub now_shortcut: Option<String>,
    pub shortcut: Option<String>,
}

impl Default for PanelChoices {
    fn default() -> Self {
        Self {
            now_shortcut: NOW_KEYS.map(Into::into),
            shortcut: Some(COPIED_KEYS.into()),
        }
    }
}

impl PanelChoices {
    pub fn keys_of(&self, part: Part) -> Option<&str> {
        match part {
            Part::Now => self.now_shortcut.as_deref(),
            Part::Copied => self.shortcut.as_deref(),
        }
    }

    pub fn choose(&mut self, part: Part, keys: Option<String>) {
        match part {
            Part::Now => self.now_shortcut = keys,
            Part::Copied => self.shortcut = keys,
        }
    }
}

fn as_in_every_version_before() -> bool {
    true
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Allowed {
    #[serde(default = "as_in_every_version_before")]
    pub wake: bool,
    #[serde(default = "as_in_every_version_before")]
    pub adb: bool,
    pub power: bool,
    pub terminal: bool,
    pub agent: bool,
    pub folders: bool,
    pub explorer: bool,
    pub receive_folder: Option<String>,
    pub mirror: bool,
    pub paste: bool,
}

impl Allowed {
    pub fn needs_a_known_hub(&self) -> bool {
        let without_a_known_hub = Self {
            wake: self.wake,
            adb: self.adb,
            power: self.power,
            paste: self.paste,
            ..Self::default()
        };
        *self != without_a_known_hub
    }

    pub fn names(&self, rights: &Rights) -> Vec<&'static str> {
        let Self {
            wake,
            adb,
            power,
            terminal,
            agent,
            folders,
            explorer,
            receive_folder,
            mirror,
            paste,
        } = self;
        [
            (receive_folder.is_some(), rights.receiving),
            (*terminal, rights.terminal),
            (*agent, rights.agents),
            (*folders, rights.folders),
            (*explorer, rights.explorer),
            (*mirror, rights.mirror),
            (*paste, rights.paste),
            (*wake, rights.wake),
            (*adb, rights.adb),
            (*power, rights.sleep),
            (*power, rights.shutdown),
        ]
        .into_iter()
        .filter_map(|(is_on, name)| is_on.then_some(name))
        .collect()
    }
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Settings {
    #[serde(skip_serializing_if = "Option::is_none")]
    pub update_put_off: Option<PutOff>,
    pub hub: Option<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub other_addresses: Vec<String>,
    pub hub_device: Option<String>,
    pub theme: Theme,
    pub color: Color,
    pub size_percent: u16,
    pub language: Language,
    pub node: bool,
    #[serde(flatten)]
    pub allowed: Allowed,
    pub agent_folders: Vec<String>,
    pub stay_awake: bool,
    pub tray: bool,
    pub notifications: bool,
    pub clipboard: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub clipboard_told_for: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub pictures_told_for: Option<String>,
    pub panel: PanelChoices,
    pub update_by_itself: bool,
}

impl Default for Settings {
    fn default() -> Self {
        Self {
            update_put_off: None,
            hub: None,
            other_addresses: Vec::new(),
            hub_device: None,
            theme: Theme::default(),
            color: Color::default(),
            size_percent: USUAL_SIZE,
            language: Language::default(),
            node: true,
            allowed: Allowed::default(),
            agent_folders: Vec::new(),
            stay_awake: true,
            tray: true,
            notifications: true,
            clipboard: true,
            clipboard_told_for: None,
            pictures_told_for: None,
            panel: PanelChoices::default(),
            update_by_itself: true,
        }
    }
}

impl Settings {
    fn of_a_new_computer() -> Self {
        let allowed = Allowed {
            wake: true,
            adb: true,
            power: true,
            ..Allowed::default()
        };
        Self {
            allowed,
            ..Self::default()
        }
    }

    pub fn zoom(&self) -> f64 {
        f64::from(self.size_percent.clamp(SMALLEST_SIZE, LARGEST_SIZE)) / f64::from(USUAL_SIZE)
    }

    pub fn use_hub(&mut self, hub: Option<String>) -> Allowed {
        if self.hub == hub {
            return Allowed::default();
        }
        let mut taken = mem::take(&mut self.allowed);
        if self.hub.is_none() {
            self.allowed = Allowed {
                wake: mem::take(&mut taken.wake),
                adb: mem::take(&mut taken.adb),
                power: mem::take(&mut taken.power),
                ..Allowed::default()
            };
        }
        self.hub_device = None;
        self.other_addresses.clear();
        self.hub = hub;
        taken
    }

    pub fn shows_page_of_agent(&self, url: &Url) -> bool {
        self.hub
            .iter()
            .chain(&self.other_addresses)
            .any(|hub| is_page_of_agent(url, hub))
    }

    pub fn add_agent_folder(&mut self, folder: String) {
        if !self.agent_folders.contains(&folder) {
            self.agent_folders.push(folder);
        }
    }

    pub fn remove_agent_folder(&mut self, folder: &str) {
        self.agent_folders.retain(|known| known != folder);
        if self.agent_folders.is_empty() {
            self.allowed.agent = false;
        }
    }
}

pub struct SettingsFile {
    path: PathBuf,
}

impl SettingsFile {
    pub fn new(folder: &Path) -> Self {
        Self {
            path: folder.join("settings.json"),
        }
    }

    pub fn load(&self) -> Settings {
        let text = match fs::read(&self.path) {
            Ok(text) => text,
            Err(error) if error.kind() == io::ErrorKind::NotFound => {
                return Settings::of_a_new_computer();
            }
            Err(error) => {
                log::error!("the settings could not be read, using the defaults: {error}");
                return Settings::default();
            }
        };
        serde_json::from_slice(&text).unwrap_or_else(|error| {
            log::error!("the settings are damaged, using the defaults: {error}");
            Settings::default()
        })
    }

    pub fn save(&self, settings: &Settings) -> io::Result<()> {
        if let Some(folder) = self.path.parent() {
            fs::create_dir_all(folder)?;
        }
        let unfinished = self.path.with_extension("json.new");
        let mut file = fs::File::create(&unfinished)?;
        file.write_all(&serde_json::to_vec_pretty(settings)?)?;
        file.sync_all()?;
        drop(file);
        fs::rename(&unfinished, &self.path)
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    #[test]
    fn later_is_one_day_for_one_version() {
        let now = UNIX_EPOCH + Duration::from_hours(500_000);
        let after = |seconds| now + Duration::from_secs(seconds);
        let put_off = PutOff::new("two", now);
        assert!(put_off.holds("two", now));
        assert!(put_off.holds("two", after(A_DAY - 1)));
        assert!(!put_off.holds("two", after(A_DAY)));
        assert!(!put_off.holds("three", now));
        assert!(!put_off.holds("two", UNIX_EPOCH));
    }

    fn chosen() -> Settings {
        Settings {
            hub: Some("http://hub.test:7420".into()),
            other_addresses: vec!["http://[fd7a:115c:a1e0::1]:7420".into()],
            hub_device: Some("nHUB1CNTRL".into()),
            allowed: Allowed {
                wake: true,
                adb: true,
                power: true,
                terminal: true,
                agent: true,
                folders: true,
                explorer: true,
                receive_folder: Some("/work/received".into()),
                mirror: true,
                paste: true,
            },
            agent_folders: vec!["/work/one".into()],
            stay_awake: false,
            tray: false,
            ..Settings::default()
        }
    }

    #[test]
    fn a_new_computer_gives_nobody_a_shell_or_its_notifications() {
        let folder = tempfile::tempdir().unwrap();
        let settings = SettingsFile::new(folder.path()).load();
        assert_eq!(settings, Settings::of_a_new_computer());
        assert!(!settings.allowed.terminal && !settings.allowed.agent && !settings.allowed.mirror);
        assert!(!settings.allowed.folders && !settings.allowed.explorer);
        assert!(!settings.allowed.paste);
        assert_eq!(settings.allowed.receive_folder, None);
    }

    #[test]
    fn settings_come_back_after_a_restart() {
        let folder = tempfile::tempdir().unwrap();
        let nested = folder.path().join("not/yet/there");
        SettingsFile::new(&nested).save(&chosen()).unwrap();
        assert_eq!(SettingsFile::new(&nested).load(), chosen());
        SettingsFile::new(&nested)
            .save(&Settings::default())
            .unwrap();
        assert_eq!(SettingsFile::new(&nested).load(), Settings::default());
        assert_eq!(fs::read_dir(&nested).unwrap().count(), 1);
    }

    #[test]
    fn damaged_settings_turn_the_dangerous_parts_off() {
        let folder = tempfile::tempdir().unwrap();
        let file = SettingsFile::new(folder.path());
        for text in ["", "{\"terminal\":true", "{\"terminal\":\"yes\"}", "[]"] {
            fs::write(folder.path().join("settings.json"), text).unwrap();
            assert_eq!(file.load(), Settings::default(), "{text}");
        }
    }

    #[test]
    fn settings_of_an_older_version_keep_what_they_have() {
        let folder = tempfile::tempdir().unwrap();
        let text = r#"{"hub":"http://hub.test:7420","terminal":true,"removed":1}"#;
        fs::write(folder.path().join("settings.json"), text).unwrap();
        let settings = SettingsFile::new(folder.path()).load();
        assert_eq!(settings.hub.as_deref(), Some("http://hub.test:7420"));
        assert!(settings.node && settings.tray && settings.stay_awake && !settings.allowed.mirror);
        assert!(settings.update_by_itself && settings.allowed.terminal);
        assert!(
            !settings.allowed.power,
            "an update let others turn this computer off"
        );
    }

    #[test]
    fn an_update_keeps_waking_and_phones_on_until_somebody_turns_them_off() {
        let folder = tempfile::tempdir().unwrap();
        let file = SettingsFile::new(folder.path());
        let before = r#"{"hub":"http://hub.test:7420","hubDevice":"nHUB1CNTRL","theme":"system","node":true,"power":false,"terminal":false,"agent":false,"folders":false,"receiveFolder":null,"mirror":false,"agentFolders":[],"stayAwake":true,"tray":true,"notifications":true,"clipboard":true,"panel":{"nowShortcut":null,"shortcut":null},"updateByItself":true}"#;
        fs::write(folder.path().join("settings.json"), before).unwrap();
        let mut settings = file.load();
        assert!(settings.allowed.wake && settings.allowed.adb);
        assert!(!settings.allowed.needs_a_known_hub());
        settings.allowed.wake = false;
        settings.allowed.adb = false;
        file.save(&settings).unwrap();
        assert_eq!(file.load(), settings, "a restart turned them on again");
    }

    #[test]
    fn a_damaged_size_still_shows_a_page_that_can_be_read() {
        for (kept, zoom) in [("125", 1.25), ("0", 0.5), ("9000", 2.0)] {
            let settings = format!(r#"{{"sizePercent":{kept}}}"#);
            let settings = serde_json::from_str::<Settings>(&settings).unwrap();
            assert!((settings.zoom() - zoom).abs() < f64::EPSILON, "{kept}");
        }
        assert!((Settings::default().zoom() - 1.0).abs() < f64::EPSILON);
    }

    #[test]
    fn a_choice_of_a_later_version_loses_no_other_setting() {
        let settings = r#"{"language":"de","theme":"paper","color":"gold","hub":"http://hub.test:7420","terminal":true}"#;
        let settings = serde_json::from_str::<Settings>(settings).unwrap();
        assert_eq!(settings.language, Language::English);
        assert_eq!(settings.theme, Theme::System);
        assert_eq!(settings.color, Color::Indigo);
        assert_eq!(settings.hub.as_deref(), Some("http://hub.test:7420"));
        assert!(settings.allowed.terminal);
    }

    #[test]
    fn a_page_of_an_agent_shows_at_each_address_of_the_hub() {
        let settings = chosen();
        for (hub, expected) in [
            ("http://hub.test:7420", true),
            ("http://[fd7a:115c:a1e0::1]:7420", true),
            ("http://other.test:7420", false),
        ] {
            let page = format!("{hub}/api/v1/agent-pages/0a-1f/view");
            assert_eq!(
                settings.shows_page_of_agent(&page.parse().unwrap()),
                expected
            );
        }
    }

    #[test]
    fn another_hub_does_not_inherit_a_right() {
        let mut settings = chosen();
        let taken = settings.use_hub(Some("http://hub.test:7420".into()));
        assert_eq!(taken, Allowed::default());
        assert_eq!(settings, chosen());
        let taken = settings.use_hub(Some("http://other.test:7420".into()));
        assert_eq!(taken, chosen().allowed);
        assert_eq!(settings.allowed, Allowed::default());
        assert_eq!(settings.hub_device, None);
        assert!(settings.other_addresses.is_empty());
        assert_eq!(settings.agent_folders, ["/work/one"]);
        assert_eq!(settings.hub.as_deref(), Some("http://other.test:7420"));
    }

    #[test]
    fn leaving_a_hub_takes_the_right_away_for_good() {
        let mut settings = chosen();
        settings.use_hub(None);
        settings.use_hub(Some("http://hub.test:7420".into()));
        assert_eq!(settings.allowed, Allowed::default());
    }

    #[test]
    fn the_first_hub_may_wake_control_phones_and_turn_off_and_no_other() {
        let mut settings = Settings::of_a_new_computer();
        let taken = settings.use_hub(Some("http://hub.test:7420".into()));
        assert!(taken.names(&Language::English.words().rights).is_empty());
        assert_eq!(settings.allowed, Settings::of_a_new_computer().allowed);
        let taken = settings.use_hub(Some("http://other.test:7420".into()));
        assert_eq!(
            taken.names(&Language::English.words().rights),
            [
                "waking other devices",
                "control of phones",
                "sleep",
                "shutdown"
            ]
        );
        assert_eq!(settings.allowed, Allowed::default());
    }

    #[test]
    fn only_what_a_first_hub_may_do_works_before_the_hub_is_known() {
        let mut allowed = Settings::of_a_new_computer().allowed;
        allowed.paste = true;
        assert!(!allowed.needs_a_known_hub());
        allowed.mirror = true;
        assert!(allowed.needs_a_known_hub());
    }

    #[test]
    fn agents_stop_with_their_last_folder() {
        let mut settings = chosen();
        settings.add_agent_folder("/work/two".into());
        settings.add_agent_folder("/work/two".into());
        assert_eq!(settings.agent_folders, ["/work/one", "/work/two"]);
        settings.remove_agent_folder("/work/one");
        assert!(settings.allowed.agent);
        settings.remove_agent_folder("/work/two");
        assert!(!settings.allowed.agent);
    }
}
