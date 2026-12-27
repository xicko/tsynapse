use std::{
    fs,
    io::{self, Write},
    path::{Path, PathBuf},
    time::{SystemTime, UNIX_EPOCH},
};

use serde::{Deserialize, Serialize};
use tauri::Url;

use crate::{address::is_page_of_agent, panel::Part};

const A_DAY: u64 = 24 * 60 * 60;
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
    #[default]
    System,
    Dark,
    Light,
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
    pub node: bool,
    pub power: bool,
    pub terminal: bool,
    pub agent: bool,
    pub agent_folders: Vec<String>,
    pub folders: bool,
    pub receive_folder: Option<String>,
    pub mirror: bool,
    pub stay_awake: bool,
    pub tray: bool,
    pub notifications: bool,
    pub clipboard: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub clipboard_told_for: Option<String>,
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
            node: true,
            power: false,
            terminal: false,
            agent: false,
            agent_folders: Vec::new(),
            folders: false,
            receive_folder: None,
            mirror: false,
            stay_awake: true,
            tray: true,
            notifications: true,
            clipboard: true,
            clipboard_told_for: None,
            panel: PanelChoices::default(),
            update_by_itself: true,
        }
    }
}

impl Settings {
    fn of_a_new_computer() -> Self {
        Self {
            power: true,
            ..Self::default()
        }
    }

    pub fn use_hub(&mut self, hub: Option<String>) {
        if self.hub != hub {
            self.terminal = false;
            self.agent = false;
            self.folders = false;
            self.receive_folder = None;
            self.mirror = false;
            self.hub_device = None;
            self.other_addresses.clear();
            self.hub = hub;
        }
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
            self.agent = false;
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
        let now = UNIX_EPOCH + Duration::from_secs(1_800_000_000);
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
            terminal: true,
            agent: true,
            agent_folders: vec!["/work/one".into()],
            folders: true,
            receive_folder: Some("/work/received".into()),
            mirror: true,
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
        assert!(!settings.terminal && !settings.agent && !settings.mirror);
        assert!(!settings.folders);
        assert_eq!(settings.receive_folder, None);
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
        let text = r#"{"hub":"http://hub.test:7420","removed":1}"#;
        fs::write(folder.path().join("settings.json"), text).unwrap();
        let settings = SettingsFile::new(folder.path()).load();
        assert_eq!(settings.hub.as_deref(), Some("http://hub.test:7420"));
        assert!(settings.node && settings.tray && settings.stay_awake && !settings.mirror);
        assert!(settings.update_by_itself);
        assert!(
            !settings.power,
            "an update let others turn this computer off"
        );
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
        settings.use_hub(Some("http://hub.test:7420".into()));
        assert_eq!(settings, chosen());
        settings.use_hub(Some("http://other.test:7420".into()));
        assert!(!settings.terminal && !settings.agent && !settings.mirror);
        assert!(!settings.folders);
        assert_eq!(settings.hub_device, None);
        assert!(settings.other_addresses.is_empty());
        assert_eq!(settings.receive_folder, None);
        assert_eq!(settings.agent_folders, ["/work/one"]);
        assert_eq!(settings.hub.as_deref(), Some("http://other.test:7420"));
    }

    #[test]
    fn leaving_a_hub_takes_the_right_away_for_good() {
        let mut settings = chosen();
        settings.use_hub(None);
        settings.use_hub(Some("http://hub.test:7420".into()));
        assert!(!settings.terminal && !settings.agent && !settings.mirror);
    }

    #[test]
    fn agents_stop_with_their_last_folder() {
        let mut settings = chosen();
        settings.add_agent_folder("/work/two".into());
        settings.add_agent_folder("/work/two".into());
        assert_eq!(settings.agent_folders, ["/work/one", "/work/two"]);
        settings.remove_agent_folder("/work/one");
        assert!(settings.agent);
        settings.remove_agent_folder("/work/two");
        assert!(!settings.agent);
    }
}
