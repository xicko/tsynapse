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
    is_silent: bool,
    clipboard: bool,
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
        let is_wanted = settings.notifications || settings.clipboard;
        let hub = settings.hub.clone().filter(|_| is_wanted)?;
        let device = agreed_device(settings);
        let receive_folder = settings
            .allowed
            .receive_folder
            .clone()
            .filter(|_| settings.node && device.is_some());
        Some(Self {
            receive_folder,
            is_silent: !settings.notifications,
            clipboard: settings.clipboard,
            ..Self::new("news", hub, device, None)
        })
    }

    pub fn deliveries(settings: &Settings, downloads: Option<String>) -> Option<Self> {
        let hub = settings.hub.clone()?;
        Some(Self {
            receive_folder: downloads,
            ..Self::new("deliver", hub, agreed_device(settings), None)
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
            is_silent: false,
            clipboard: false,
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
        for (name, is_on) in [
            ("TSYN_NEWS_SILENT", self.is_silent),
            ("TSYN_NEWS_CLIPBOARD", self.clipboard),
        ] {
            if is_on {
                set(name, "true".into());
            }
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
    let is_agreed = settings.allowed.needs_a_known_hub();
    settings.hub_device.clone().filter(|_| is_agreed)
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
mod tests;
