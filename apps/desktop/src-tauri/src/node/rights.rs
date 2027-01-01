use std::{ffi::OsString, path::Path};

use serde::Serialize;

use crate::settings::{Allowed, Settings};

const NOTIFICATIONS: &str = "notifications";

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Rights {
    capabilities: Vec<&'static str>,
    agent_folders: Vec<String>,
    receive_folder: Option<String>,
    stay_awake: bool,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Change<'a> {
    capabilities: &'a [&'static str],
    agent_roots: &'a [String],
    receive_dir: &'a str,
    hub_device: &'a str,
    notification_reader: &'a str,
    stay_awake: bool,
}

impl Rights {
    pub fn of(settings: &Settings, is_agreed: bool) -> Self {
        let Allowed {
            wake,
            adb,
            power,
            terminal,
            agent,
            folders,
            explorer,
            receive_folder,
            mirror,
            camera,
            paste: _,
        } = &settings.allowed;
        let mut rights = Self {
            capabilities: vec!["battery"],
            agent_folders: Vec::new(),
            receive_folder: None,
            stay_awake: settings.stay_awake,
        };
        if *wake {
            rights.capabilities.push("wake");
        }
        if *adb {
            rights.capabilities.push("adb");
        }
        if *power {
            rights.capabilities.push("power");
        }
        if !is_agreed {
            return rights;
        }
        if receive_folder.is_some() {
            rights.capabilities.push("files");
            rights.receive_folder.clone_from(receive_folder);
        }
        if *terminal {
            rights.capabilities.push("terminal");
        }
        if *agent && !settings.agent_folders.is_empty() {
            rights.capabilities.push("agent");
            rights.agent_folders.clone_from(&settings.agent_folders);
        }
        if *folders {
            rights.capabilities.push("folders");
        }
        if *explorer {
            rights.capabilities.push("explorer");
        }
        if *mirror {
            rights.capabilities.push(NOTIFICATIONS);
        }
        if *camera {
            rights.capabilities.push("camera");
        }
        rights
    }

    fn reader<'a>(&self, app: Option<&'a Path>) -> Option<&'a Path> {
        app.filter(|_| self.capabilities.contains(&NOTIFICATIONS))
    }

    pub fn variables(&self, app: Option<&Path>) -> Vec<(&'static str, OsString)> {
        let mut variables = vec![("TSYN_NODE_CAPABILITIES", self.capabilities.join(",").into())];
        if !self.agent_folders.is_empty() {
            variables.push(("TSYN_AGENT_ROOTS", self.agent_folders.join(",").into()));
        }
        if let Some(folder) = &self.receive_folder {
            variables.push(("TSYN_RECEIVE_DIR", folder.into()));
        }
        if let Some(reader) = self.reader(app) {
            variables.push(("TSYN_NOTIFICATION_READER", reader.into()));
        }
        if !self.stay_awake {
            variables.push(("TSYN_NODE_STAY_AWAKE", "false".into()));
        }
        variables
    }

    pub fn as_change(&self, device: Option<&str>, app: Option<&Path>) -> Option<String> {
        let reader = self.reader(app).map(Path::to_string_lossy);
        serde_json::to_string(&Change {
            capabilities: &self.capabilities,
            agent_roots: &self.agent_folders,
            receive_dir: self.receive_folder.as_deref().unwrap_or_default(),
            hub_device: device.unwrap_or_default(),
            notification_reader: reader.as_deref().unwrap_or_default(),
            stay_awake: self.stay_awake,
        })
        .ok()
    }
}
