use std::{
    env,
    ffi::{OsStr, OsString},
    io,
    os::unix::process::CommandExt,
    path::{Path, PathBuf},
    process::{Command, ExitCode, Stdio},
    sync::{Arc, Mutex, PoisonError},
};

use tauri::{AppHandle, Manager, async_runtime::spawn_blocking};
use tauri_plugin_updater::{Error as UpdaterError, Update};

use super::{
    follower::Failure,
    trial::{PACE, Trial, accompany},
};
use crate::{
    error::{Error, Result},
    login::stays_there,
    window::HIDDEN,
};

const HAND_OVER: &str = "--hand-over";

static COMPANION: Mutex<Option<std::process::Child>> = Mutex::new(None);

pub fn folder_to_watch(arguments: impl IntoIterator<Item = OsString>) -> Option<PathBuf> {
    let mut arguments = arguments.into_iter().skip(1);
    if arguments.next()? != HAND_OVER {
        return None;
    }
    arguments.next().map(PathBuf::from)
}

pub fn watch(folder: &Path) -> ExitCode {
    match accompany(folder, io::stdin(), open, PACE) {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("the version before could not be brought back: {error}");
            ExitCode::FAILURE
        }
    }
}

fn open(bundle: &Path) -> io::Result<()> {
    let opened = Command::new("/usr/bin/open")
        .arg("-g")
        .arg(bundle)
        .args(["--args", HIDDEN])
        .status()?;
    if opened.success() {
        Ok(())
    } else {
        Err(io::Error::other(opened.to_string()))
    }
}

fn bundle_of(program: &Path) -> Option<&Path> {
    program
        .ancestors()
        .nth(3)
        .filter(|bundle| bundle.extension() == Some(OsStr::new("app")))
}

fn may_write(path: &Path) -> bool {
    Command::new("/bin/test")
        .arg("-w")
        .arg(path)
        .status()
        .is_ok_and(|answer| answer.success())
}

pub fn works_by_itself() -> bool {
    let Ok(program) = env::current_exe() else {
        return false;
    };
    stays_there(&program)
        && bundle_of(&program)
            .is_some_and(|bundle| may_write(bundle) && bundle.parent().is_some_and(may_write))
}

pub fn arrive(app: &AppHandle, folder: &Path) -> Option<Failure> {
    let trial = Arc::new(Trial::new(folder));
    let came_back = trial.arrive(&app.package_info().version.to_string());
    app.manage(trial);
    came_back
}

pub fn reached_the_hub(app: &AppHandle) {
    if let Some(trial) = app.try_state::<Arc<Trial>>() {
        trial.reached_the_hub();
    }
}

pub fn leave(app: &AppHandle) {
    if let Some(trial) = app.try_state::<Arc<Trial>>() {
        trial.leave();
    }
}

pub async fn replace(
    app: &AppHandle,
    update: &Update,
    release: String,
    content: Vec<u8>,
) -> Result<()> {
    let program = env::current_exe().map_err(Error::OwnProgram)?;
    let bundle = bundle_of(&program)
        .filter(|_| stays_there(&program))
        .ok_or(Error::NotInstalled)?
        .to_owned();
    let trial = Arc::clone(&app.state::<Arc<Trial>>());
    let update = update.clone();
    let replaced = spawn_blocking(move || -> Result<io::Result<()>> {
        let kept = trial
            .begin(&bundle, &update.version, &release)
            .map_err(UpdaterError::Io)?;
        if let Err(error) = update.install(content) {
            trial.forget();
            return Err(error.into());
        }
        let inside = program.strip_prefix(&bundle).unwrap_or(&program);
        Ok(hand_over(&kept.join(inside), trial.folder()))
    });
    if let Err(error) = replaced.await?? {
        log::error!("nothing watches the start of the new version: {error}");
        app.request_restart();
    } else {
        app.exit(0);
    }
    Ok(())
}

fn hand_over(program: &Path, folder: &Path) -> io::Result<()> {
    let companion = Command::new(program)
        .arg(HAND_OVER)
        .arg(folder)
        .stdin(Stdio::piped())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .process_group(0)
        .spawn()?;
    *COMPANION.lock().unwrap_or_else(PoisonError::into_inner) = Some(companion);
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_companion_of_an_update_is_told_to_watch() {
        let given = |arguments: &[&str]| folder_to_watch(arguments.iter().map(OsString::from));
        assert_eq!(given(&["tsynapse"]), None);
        assert_eq!(given(&["tsynapse", "--hidden"]), None);
        assert_eq!(given(&["tsynapse", "--hand-over"]), None);
        assert_eq!(
            given(&["tsynapse", "--hand-over", "/config/update"]),
            Some("/config/update".into())
        );
    }

    #[test]
    fn a_program_outside_an_app_is_never_replaced() {
        let of = |path: &'static str| bundle_of(Path::new(path));
        assert_eq!(
            of("/Applications/tsynapse.app/Contents/MacOS/tsynapse"),
            Some(Path::new("/Applications/tsynapse.app"))
        );
        assert_eq!(of("/work/target/release/tsynapse"), None);
        assert!(!works_by_itself());
    }

    #[test]
    fn a_folder_that_others_own_is_left_to_a_press() {
        let folder = tempfile::tempdir().unwrap();
        assert!(may_write(folder.path()));
        assert!(!may_write(Path::new("/System")));
    }
}
