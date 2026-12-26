use std::{fs, io, path::Path};

pub fn forget(folder: &Path, app: &str) -> io::Result<()> {
    let beginning = format!("{app}-");
    for entry in fs::read_dir(folder)?.flatten() {
        let name = entry.file_name();
        let is_from_an_update = name
            .to_str()
            .and_then(|name| name.strip_prefix(&beginning))
            .is_some_and(|rest| rest.contains("-updater-"));
        if is_from_an_update && let Err(error) = fs::remove_dir_all(entry.path()) {
            log::debug!("the installer of an earlier update stays: {error}");
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_installers_of_earlier_updates_are_removed() {
        let folder = tempfile::tempdir().unwrap();
        let make = |name: &str| {
            fs::create_dir(folder.path().join(name)).unwrap();
            fs::write(folder.path().join(name).join("one.exe"), "one").unwrap();
        };
        let others = ["other-1.2.3-updater-a1", "tsynapse-notes", "updater-a1"];
        for name in [
            "tsynapse-1.2.3-updater-aB3dE6",
            "tsynapse-2026.12.26-updater-x",
        ]
        .into_iter()
        .chain(others)
        {
            make(name);
        }
        forget(folder.path(), "tsynapse").unwrap();
        let mut left: Vec<_> = fs::read_dir(folder.path())
            .unwrap()
            .map(|entry| entry.unwrap().file_name().into_string().unwrap())
            .collect();
        left.sort();
        assert_eq!(left, others);
    }
}
