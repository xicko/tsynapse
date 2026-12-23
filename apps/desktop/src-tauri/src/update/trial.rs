use std::{
    fs::{self, File, TryLockError},
    io::{self, Read},
    path::{Path, PathBuf},
    process::Command,
    sync::{Mutex, PoisonError},
    thread::sleep,
    time::{Duration, Instant},
};

use serde::{Deserialize, Serialize, de::DeserializeOwned};

use super::follower::Failure;

const DID_NOT_OPEN: &str = "macOS could not open it, so the version before is back";
const DID_NOT_START: &str = "it did not start, so the version before is back";
const STOPPED: &str = "it stopped before it reached the hub, so the version before is back";

#[derive(Clone, Copy)]
pub struct Pace {
    pub start: Duration,
    pub proof: Duration,
    pub look: Duration,
}

pub const PACE: Pace = Pace {
    start: Duration::from_secs(90),
    proof: Duration::from_secs(600),
    look: Duration::from_secs(1),
};

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
struct Attempt {
    bundle: PathBuf,
    version: String,
    release: String,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
struct Return {
    release: String,
    reason: String,
}

#[derive(Clone)]
struct Folder(PathBuf);

impl Folder {
    fn attempt(&self) -> PathBuf {
        self.0.join("trial.json")
    }

    fn returned(&self) -> PathBuf {
        self.0.join("returned.json")
    }

    fn running(&self) -> PathBuf {
        self.0.join("running")
    }

    fn left(&self) -> PathBuf {
        self.0.join("left")
    }

    fn kept(&self, bundle: &Path) -> PathBuf {
        self.0
            .join("previous")
            .join(bundle.file_name().unwrap_or_default())
    }

    fn forget(&self) {
        for file in [self.attempt(), self.running(), self.left()] {
            let _ = fs::remove_file(file);
        }
        let _ = fs::remove_dir_all(self.0.join("previous"));
    }
}

pub struct Trial {
    folder: Folder,
    running: Mutex<Option<File>>,
}

impl Trial {
    pub fn new(folder: &Path) -> Self {
        Self {
            folder: Folder(folder.join("update")),
            running: Mutex::default(),
        }
    }

    pub fn arrive(&self, version: &str) -> Option<Failure> {
        match read::<Attempt>(&self.folder.attempt()) {
            Some(attempt) if attempt.version == version => {
                if let Err(error) = self.show_that_it_runs() {
                    log::error!("the new version could not say that it runs: {error}");
                }
            }
            Some(_) => self.folder.forget(),
            None => {}
        }
        read::<Return>(&self.folder.returned())
            .map(|Return { release, reason }| Failure { release, reason })
    }

    fn show_that_it_runs(&self) -> io::Result<()> {
        let running = File::create(self.folder.running())?;
        running.try_lock()?;
        *self.lock() = Some(running);
        Ok(())
    }

    pub fn begin(&self, bundle: &Path, version: &str, release: &str) -> io::Result<PathBuf> {
        self.folder.forget();
        let kept = self.folder.kept(bundle);
        if let Some(folder) = kept.parent() {
            fs::create_dir_all(folder)?;
        }
        copy(bundle, &kept)?;
        write(
            &self.folder.attempt(),
            &Attempt {
                bundle: bundle.into(),
                version: version.into(),
                release: release.into(),
            },
        )?;
        Ok(kept)
    }

    pub fn forget(&self) {
        self.folder.forget();
    }

    pub fn reached_the_hub(&self) {
        if self.lock().take().is_some() {
            log::info!("the new version works, so the one before is thrown away");
            self.folder.forget();
            let _ = fs::remove_file(self.folder.returned());
        }
    }

    pub fn leave(&self) {
        if self.lock().is_some()
            && let Err(error) = fs::write(self.folder.left(), "")
        {
            log::error!("the new version could not say that it was ended: {error}");
        }
    }

    pub fn folder(&self) -> &Path {
        &self.folder.0
    }

    fn lock(&self) -> std::sync::MutexGuard<'_, Option<File>> {
        self.running.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

pub fn accompany(
    folder: &Path,
    mut until_it_ends: impl Read,
    open: impl Fn(&Path) -> io::Result<()>,
    pace: Pace,
) -> io::Result<()> {
    let folder = Folder(folder.into());
    io::copy(&mut until_it_ends, &mut io::sink())?;
    let Some(attempt) = read::<Attempt>(&folder.attempt()) else {
        return Ok(());
    };
    let problem = match open(&attempt.bundle) {
        Ok(()) => watch(&folder, pace),
        Err(_) => Some(DID_NOT_OPEN),
    };
    let Some(reason) = problem else {
        return Ok(());
    };
    put_back(&folder.kept(&attempt.bundle), &attempt.bundle)?;
    write(
        &folder.returned(),
        &Return {
            release: attempt.release,
            reason: reason.into(),
        },
    )?;
    folder.forget();
    open(&attempt.bundle)
}

fn watch(folder: &Folder, pace: Pace) -> Option<&'static str> {
    let is_over = || !folder.attempt().exists() || folder.left().exists();
    let opened_at = Instant::now();
    while !is_over() && !folder.running().exists() {
        if opened_at.elapsed() >= pace.start {
            return Some(DID_NOT_START);
        }
        sleep(pace.look);
    }
    let started_at = Instant::now();
    while !is_over() && started_at.elapsed() < pace.proof {
        sleep(pace.look);
        if !still_runs(&folder.running()) {
            sleep(pace.look);
            return (!is_over()).then_some(STOPPED);
        }
    }
    None
}

fn still_runs(running: &Path) -> bool {
    File::open(running).is_ok_and(|file| matches!(file.try_lock(), Err(TryLockError::WouldBlock)))
}

fn put_back(kept: &Path, bundle: &Path) -> io::Result<()> {
    let beside = |name| bundle.with_file_name(format!(".tsynapse-{name}.app"));
    let (fresh, broken) = (beside("before"), beside("broken"));
    for leftover in [&fresh, &broken] {
        if leftover.exists() {
            fs::remove_dir_all(leftover)?;
        }
    }
    copy(kept, &fresh)?;
    let was_there = bundle.exists();
    if was_there {
        fs::rename(bundle, &broken)?;
    }
    if let Err(error) = fs::rename(&fresh, bundle) {
        if was_there {
            fs::rename(&broken, bundle)?;
        }
        return Err(error);
    }
    if was_there {
        fs::remove_dir_all(broken)?;
    }
    Ok(())
}

fn copy(from: &Path, to: &Path) -> io::Result<()> {
    let copied = Command::new("/usr/bin/ditto").arg(from).arg(to).output()?;
    if copied.status.success() {
        return Ok(());
    }
    Err(io::Error::other(
        String::from_utf8_lossy(&copied.stderr).trim().to_owned(),
    ))
}

fn read<T: DeserializeOwned>(path: &Path) -> Option<T> {
    serde_json::from_slice(&fs::read(path).ok()?).ok()
}

fn write(path: &Path, value: &impl Serialize) -> io::Result<()> {
    if let Some(folder) = path.parent() {
        fs::create_dir_all(folder)?;
    }
    fs::write(path, serde_json::to_vec(value)?)
}

#[cfg(test)]
mod tests;
