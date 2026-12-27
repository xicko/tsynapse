use std::{
    env, fs, io,
    path::{Path, PathBuf},
    sync::Arc,
};

use tauri::{AppHandle, async_runtime::spawn_blocking};
use tauri_plugin_autostart::{AutoLaunchManager, Error, ManagerExt};

use crate::{notify, words::words};

const PASSING_PLACES: [&str; 3] = ["/Volumes/", "/AppTranslocation/", "/update/previous/"];

pub struct Choice {
    path: PathBuf,
}

impl Choice {
    pub fn new(folder: &Path) -> Self {
        Self {
            path: folder.join("start-at-login-was-chosen"),
        }
    }

    pub fn note(&self) -> io::Result<()> {
        if let Some(folder) = self.path.parent() {
            fs::create_dir_all(folder)?;
        }
        fs::write(&self.path, "")
    }

    fn is_open(&self) -> bool {
        !self.path.exists()
    }
}

pub fn by_itself(app: AppHandle, choice: Arc<Choice>) -> impl Fn() -> bool + Send + Sync + 'static {
    move || {
        let stays = env::current_exe().is_ok_and(|program| stays_there(&program));
        if cfg!(debug_assertions) || !stays || !choice.is_open() {
            return false;
        }
        match turn_on(&app.autolaunch(), &choice) {
            Ok(is_new) => {
                if is_new {
                    say_so(app.clone());
                }
                true
            }
            Err(error) => {
                log::warn!("the app does not start by itself: {error}");
                false
            }
        }
    }
}

pub fn stays_there(program: &Path) -> bool {
    let program = program.to_string_lossy();
    !PASSING_PLACES.iter().any(|place| program.contains(place))
}

fn turn_on(start: &AutoLaunchManager, choice: &Choice) -> Result<bool, Error> {
    let was_on = start.is_enabled()?;
    if !was_on {
        start.enable()?;
    }
    choice.note()?;
    Ok(!was_on)
}

fn say_so(app: AppHandle) {
    spawn_blocking(move || {
        let note = &words().starts_by_itself;
        if let Err(error) = notify::show(&app, note.title, note.body) {
            log::warn!("nobody was told that the app starts by itself: {error}");
        }
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_choice_is_made_once() {
        let folder = tempfile::tempdir().unwrap();
        let config = folder.path().join("not/yet/there");
        assert!(Choice::new(&config).is_open());
        Choice::new(&config).note().unwrap();
        assert!(!Choice::new(&config).is_open());
    }

    #[test]
    fn an_app_that_was_not_installed_yet_does_not_start_by_itself() {
        let stays = |path: &str| stays_there(Path::new(path));
        assert!(stays("/Applications/tsynapse.app/Contents/MacOS/tsynapse"));
        assert!(!stays(
            "/Volumes/tsynapse/tsynapse.app/Contents/MacOS/tsynapse"
        ));
        assert!(!stays(
            "/private/var/folders/x/T/AppTranslocation/1/d/tsynapse.app/Contents/MacOS/tsynapse"
        ));
        assert!(!stays(
            "/config/update/previous/tsynapse.app/Contents/MacOS/tsynapse"
        ));
    }
}
