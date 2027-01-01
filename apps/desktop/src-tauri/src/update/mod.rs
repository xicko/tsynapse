#[cfg(target_os = "macos")]
mod bundle;
mod follower;
#[cfg(not(target_os = "macos"))]
mod installers;
mod place;
mod plugin;
mod question;
#[cfg(target_os = "macos")]
mod trial;

#[cfg_attr(target_os = "macos", path = "mac.rs")]
#[cfg_attr(not(target_os = "macos"), path = "elsewhere.rs")]
mod system;

use std::{path::Path, sync::Arc, thread};

use tauri::{AppHandle, Config, Manager, async_runtime::block_on};

pub use follower::Step;
pub use place::Package;
pub use system::leave;
#[cfg(target_os = "macos")]
pub use system::{folder_to_watch, watch};

use follower::{Follower, PACE};
use plugin::Shop;

use crate::{desktop::Desktop, tray};

pub struct Updates(Option<Follower>);

impl Updates {
    pub fn start(app: &AppHandle, folder: &Path, desktop: &Arc<Desktop>) -> Self {
        let came_back = system::arrive(app, folder);
        if !is_configured(app.config()) {
            return Self(None);
        }
        let follower = place::kind_of_package().map(|package| {
            let shop = Shop {
                app: app.clone(),
                desktop: Arc::clone(desktop),
                package,
                rests: false.into(),
            };
            Follower::new(shop, came_back, PACE)
        });
        Self(follower)
    }

    fn linked(&self) {
        if let Some(follower) = &self.0 {
            follower.linked();
        }
    }

    pub fn look(&self) {
        if let Some(follower) = &self.0 {
            follower.look();
        }
    }

    pub fn install(&self) {
        if let Some(follower) = &self.0 {
            follower.install();
        }
    }

    pub fn later(&self) {
        if let Some(follower) = &self.0 {
            follower.later();
        }
    }
}

pub fn package() -> Option<Package> {
    place::kind_of_package().map(Package::named)
}

pub fn is_configured(config: &Config) -> bool {
    config.plugins.0.contains_key("updater")
}

pub fn about(app: AppHandle) -> impl Fn() + Send + Sync + 'static {
    move || {
        system::reached_the_hub(&app);
        if let Some(updates) = app.try_state::<Updates>() {
            updates.linked();
        }
    }
}

fn make_room(app: &AppHandle, desktop: &Arc<Desktop>) {
    let desktop = Arc::clone(desktop);
    if thread::spawn(move || block_on(desktop.end_programs()))
        .join()
        .is_err()
    {
        log::error!("the programs could not be ended before the update");
    }
    tray::show_or_log(app, false);
}
