use std::{
    fs, io,
    path::{Path, PathBuf},
};

pub struct Comeback {
    path: PathBuf,
}

impl Comeback {
    pub fn new(folder: &Path) -> Self {
        Self {
            path: folder.join("show-window"),
        }
    }

    pub fn plan(&self) -> io::Result<()> {
        if let Some(folder) = self.path.parent() {
            fs::create_dir_all(folder)?;
        }
        fs::write(&self.path, "")
    }

    pub fn take(&self) -> bool {
        fs::remove_file(&self.path).is_ok()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_window_comes_back_once() {
        let folder = tempfile::tempdir().unwrap();
        let config = folder.path().join("not/yet/there");
        assert!(!Comeback::new(&config).take());
        Comeback::new(&config).plan().unwrap();
        assert!(Comeback::new(&config).take());
        assert!(!Comeback::new(&config).take());
    }
}
