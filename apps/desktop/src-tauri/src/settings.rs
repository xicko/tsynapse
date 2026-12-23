use std::{
    fs,
    io::{self, Write},
    path::{Path, PathBuf},
};

use serde::{Deserialize, Serialize};

use crate::error::{Error, Result};

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Theme {
    #[default]
    Dark,
    Light,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Settings {
    pub hub: Option<String>,
    pub hub_device: Option<String>,
    pub theme: Theme,
    pub node: bool,
    pub terminal: bool,
    pub agent: bool,
    pub agent_folders: Vec<String>,
    pub receive_folder: Option<String>,
    pub tray: bool,
    pub notifications: bool,
}

impl Default for Settings {
    fn default() -> Self {
        Self {
            hub: None,
            hub_device: None,
            theme: Theme::default(),
            node: true,
            terminal: false,
            agent: false,
            agent_folders: Vec::new(),
            receive_folder: None,
            tray: true,
            notifications: true,
        }
    }
}

impl Settings {
    pub fn use_hub(&mut self, hub: Option<String>) {
        if self.hub != hub {
            self.terminal = false;
            self.agent = false;
            self.receive_folder = None;
            self.hub_device = None;
            self.hub = hub;
        }
    }

    pub fn receive_into(&mut self, hub: Option<&String>, folder: Option<String>) -> Result<()> {
        if folder.is_some() && self.hub.as_ref() != hub {
            return Err(Error::AnotherHub);
        }
        self.receive_folder = folder;
        Ok(())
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
            Err(error) if error.kind() == io::ErrorKind::NotFound => return Settings::default(),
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
    use super::*;

    fn chosen() -> Settings {
        Settings {
            hub: Some("http://hub.test:7420".into()),
            hub_device: Some("nHUB1CNTRL".into()),
            terminal: true,
            agent: true,
            agent_folders: vec!["/work/one".into()],
            receive_folder: Some("/work/received".into()),
            tray: false,
            ..Settings::default()
        }
    }

    #[test]
    fn a_new_computer_gives_nobody_a_shell_or_its_notifications() {
        let folder = tempfile::tempdir().unwrap();
        let settings = SettingsFile::new(folder.path()).load();
        assert_eq!(settings, Settings::default());
        assert!(!settings.terminal && !settings.agent);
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
        assert!(settings.node && settings.tray && !settings.mirror);
    }

    #[test]
    fn another_hub_does_not_inherit_a_right() {
        let mut settings = chosen();
        settings.use_hub(Some("http://hub.test:7420".into()));
        assert_eq!(settings, chosen());
        settings.use_hub(Some("http://other.test:7420".into()));
        assert!(!settings.terminal && !settings.agent && !settings.mirror);
        assert_eq!(settings.hub_device, None);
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
    fn a_folder_for_files_counts_only_for_the_hub_it_was_chosen_for() {
        let mut settings = chosen();
        let before = settings.hub.clone();
        settings.use_hub(Some("http://other.test:7420".into()));
        let refused = settings.receive_into(before.as_ref(), Some("/work/in".into()));
        assert!(matches!(refused, Err(Error::AnotherHub)));
        assert_eq!(settings.receive_folder, None);
        let now = settings.hub.clone();
        settings
            .receive_into(now.as_ref(), Some("/work/in".into()))
            .unwrap();
        assert_eq!(settings.receive_folder.as_deref(), Some("/work/in"));
        settings.receive_into(None, None).unwrap();
        assert_eq!(settings.receive_folder, None);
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
