use std::{
    io,
    path::Path,
    process::{Command, Output},
    time::Duration,
};

use objc2_app_kit::NSWorkspace;
use tauri::async_runtime::block_on;
use tokio::{process, time::timeout};

use crate::window::HIDDEN;

const LONGEST: Duration = Duration::from_mins(2);

pub fn open(bundle: &Path) -> io::Result<()> {
    let mut command = Command::new("/usr/bin/open");
    command.args(["-n", "-g"]).arg(bundle);
    command.args(["--args", HIDDEN]);
    succeed(command, LONGEST)
}

pub fn end(bundle: &Path) {
    let Ok(bundle) = bundle.canonicalize() else {
        return;
    };
    for app in &NSWorkspace::sharedWorkspace().runningApplications() {
        let place = app.bundleURL().and_then(|address| address.to_file_path());
        if place.is_some_and(|place| place.canonicalize().is_ok_and(|place| place == bundle)) {
            app.forceTerminate();
        }
    }
}

pub fn copy(from: &Path, to: &Path) -> io::Result<()> {
    let mut command = Command::new("/usr/bin/ditto");
    command.arg(from).arg(to);
    succeed(command, LONGEST)
}

fn succeed(command: Command, longest: Duration) -> io::Result<()> {
    let Output { status, stderr, .. } = block_on(async {
        let mut command = process::Command::from(command);
        timeout(longest, command.kill_on_drop(true).output()).await
    })??;
    if status.success() {
        return Ok(());
    }
    let told = String::from_utf8_lossy(&stderr);
    Err(io::Error::other(format!("{status}: {}", told.trim())))
}

#[cfg(test)]
mod tests {
    use std::{fs, os::unix::fs::PermissionsExt, thread::sleep, time::Instant};

    use super::*;

    const INFO: &str = r#"<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>test.tsynapse.hangs</string>
<key>CFBundleExecutable</key><string>app</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSUIElement</key><true/>
</dict></plist>"#;

    fn becomes_true(is_so: impl Fn() -> bool) -> bool {
        let since = Instant::now();
        while !is_so() {
            if since.elapsed() > Duration::from_secs(30) {
                return false;
            }
            sleep(Duration::from_millis(50));
        }
        true
    }

    fn put(bundle: &Path, tells: &Path) {
        let program = bundle.join("Contents/MacOS/app");
        fs::create_dir_all(program.parent().unwrap()).unwrap();
        fs::write(bundle.join("Contents/Info.plist"), INFO).unwrap();
        let tells = tells.display();
        let script = format!("#!/bin/sh\necho $$ $1 > '{tells}'\nexec sleep 60\n");
        fs::write(&program, script).unwrap();
        fs::set_permissions(&program, fs::Permissions::from_mode(0o755)).unwrap();
    }

    fn started(tells: &Path) -> String {
        let read = || fs::read_to_string(tells).unwrap_or_default();
        assert!(becomes_true(|| read().ends_with(" --hidden\n")));
        read().split_once(' ').unwrap().0.into()
    }

    fn is_gone(process: &str) -> bool {
        let look = || Command::new("/bin/ps").args(["-p", process]).output();
        becomes_true(|| !look().unwrap().status.success())
    }

    #[test]
    fn an_app_that_hangs_makes_room_for_the_one_in_its_place() {
        let folder = tempfile::tempdir().unwrap();
        let bundle = folder.path().join("app.app");
        let [new, old] = ["new", "old"].map(|name| folder.path().join(name));
        put(&bundle, &new);
        open(&bundle).unwrap();
        let hangs = started(&new);
        end(&bundle);
        assert!(is_gone(&hangs));
        fs::remove_dir_all(&bundle).unwrap();
        put(&bundle, &old);
        open(&bundle).unwrap();
        let ended = Command::new("/bin/kill").arg(started(&old)).status();
        assert!(ended.unwrap().success());
    }

    #[test]
    fn a_program_that_hangs_is_given_up() {
        let mut hangs = Command::new("/bin/sleep");
        hangs.arg("60");
        let given_up = succeed(hangs, Duration::from_millis(50)).unwrap_err();
        assert_eq!(given_up.kind(), io::ErrorKind::TimedOut);
    }

    #[test]
    fn a_copy_that_fails_says_why() {
        let folder = tempfile::tempdir().unwrap();
        let missing = folder.path().join("missing.app");
        let error = copy(&missing, &folder.path().join("copy.app")).unwrap_err();
        assert!(error.to_string().contains("missing.app"), "{error}");
    }
}
