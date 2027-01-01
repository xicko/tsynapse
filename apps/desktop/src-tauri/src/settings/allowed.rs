use serde::{Deserialize, Serialize};

use crate::words::Rights;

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
    pub camera: bool,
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
            camera,
            paste,
        } = self;
        [
            (receive_folder.is_some(), rights.receiving),
            (*terminal, rights.terminal),
            (*agent, rights.agents),
            (*folders, rights.folders),
            (*explorer, rights.explorer),
            (*mirror, rights.mirror),
            (*camera, rights.camera),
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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_what_a_first_hub_may_do_works_before_the_hub_is_known() {
        let allowed = Allowed {
            wake: true,
            adb: true,
            power: true,
            paste: true,
            ..Allowed::default()
        };
        assert!(!allowed.needs_a_known_hub());
        let mirrors = Allowed {
            mirror: true,
            ..allowed.clone()
        };
        let shows_its_camera = Allowed {
            camera: true,
            ..allowed
        };
        assert!(mirrors.needs_a_known_hub() && shows_its_camera.needs_a_known_hub());
    }
}
