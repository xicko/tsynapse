use std::{
    fs::{self, File},
    io::{self, ErrorKind, Write},
    path::{Path, PathBuf},
    sync::Mutex,
};

use fs4::available_space;
use tempfile::{NamedTempFile, TempPath};

use super::{Place, Shown, State, ToSend};
use crate::error::{Error, Result};

const KEPT_FREE: u64 = 5 << 30;

pub struct Copy {
    pub page: String,
    path: TempPath,
    size: u64,
    there: u64,
}

impl Copy {
    fn missing(&self) -> u64 {
        self.size - self.there
    }
}

impl ToSend {
    pub fn new(folder_of_copies: PathBuf) -> Self {
        delete_left_ones(&folder_of_copies);
        Self {
            state: Mutex::default(),
            folder_of_copies,
        }
    }

    pub fn begin_copy(&self, page: &str, size: u64) -> Result<Option<u32>> {
        fs::create_dir_all(&self.folder_of_copies)
            .and_then(|()| available_space(&self.folder_of_copies))
            .and_then(|free| self.begin_with(free, page, size))
            .map_err(Error::NotCopied)
    }

    fn begin_with(&self, free: u64, page: &str, size: u64) -> io::Result<Option<u32>> {
        let mut state = self.state();
        let promised: u64 = state.copies.values().map(Copy::missing).sum();
        if free.saturating_sub(promised + KEPT_FREE) < size {
            return Ok(None);
        }
        let path = NamedTempFile::new_in(&self.folder_of_copies)?.into_temp_path();
        state.last += 1;
        let id = state.last;
        let copy = Copy {
            page: page.to_owned(),
            path,
            size,
            there: 0,
        };
        state.copies.insert(id, copy);
        Ok(Some(id))
    }

    pub fn add_to_copy(&self, page: &str, id: u32, piece: &[u8]) -> Result<()> {
        self.write(page, id, piece).map_err(Error::NotCopied)
    }

    fn write(&self, page: &str, id: u32, piece: &[u8]) -> io::Result<()> {
        let length = u64::try_from(piece.len()).map_err(io::Error::other)?;
        let state = self.state();
        let copy = state.copies.get(&id).filter(|copy| copy.page == page);
        let path = match copy {
            None => return Err(ErrorKind::NotFound.into()),
            Some(copy) if copy.missing() < length => return Err(ErrorKind::InvalidInput.into()),
            Some(copy) => copy.path.to_path_buf(),
        };
        drop(state);
        File::options().append(true).open(&path)?.write_all(piece)?;
        let about = fs::metadata(&path)?;
        let mut state = self.state();
        let State { copies, shown, .. } = &mut *state;
        let copy = copies.get_mut(&id).ok_or(ErrorKind::NotFound)?;
        copy.there = about.len();
        if copy.missing() == 0 {
            let page = copy.page.clone();
            let place = Place::new(path, None, &about);
            shown.insert(id, Shown { page, place });
        }
        Ok(())
    }
}

fn delete_left_ones(folder: &Path) {
    match fs::remove_dir_all(folder) {
        Err(error) if error.kind() != ErrorKind::NotFound => {
            log::warn!("copies of files that were sent could not be deleted: {error}");
        }
        _ => {}
    }
}

#[cfg(test)]
mod tests {
    use tempfile::{TempDir, tempdir};

    use super::*;

    const PAGE: &str = "main";

    fn left_in(folder: &TempDir) -> usize {
        fs::read_dir(folder.path().join("copies")).map_or(0, Iterator::count)
    }

    fn empty() -> (ToSend, TempDir) {
        let folder = tempdir().unwrap();
        let copies = folder.path().join("copies");
        fs::create_dir_all(&copies).unwrap();
        fs::write(copies.join("left"), "by an app that was killed").unwrap();
        let files = ToSend::new(copies.clone());
        assert_eq!(left_in(&folder), 0);
        fs::create_dir(copies).unwrap();
        (files, folder)
    }

    #[test]
    fn a_copy_is_handed_over_only_when_it_is_whole() {
        let (files, folder) = empty();
        let id = files.begin_copy(PAGE, 6).unwrap().unwrap();
        files.add_to_copy(PAGE, id, b"let").unwrap();
        assert!(files.add_to_copy("session-1", id, b"ter").is_err());
        assert!(files.place_of(PAGE, id).is_err());
        assert!(
            files.add_to_copy(PAGE, id, b"ters").is_err(),
            "more than it said"
        );
        files.add_to_copy(PAGE, id, b"ter").unwrap();
        assert_eq!(
            fs::read(files.place_of(PAGE, id).unwrap()).unwrap(),
            b"letter"
        );
        files.forget(PAGE, &[id]);
        assert_eq!(left_in(&folder), 0);
        assert!(files.place_of(PAGE, id).is_err());
        assert!(files.add_to_copy(PAGE, id, b"").is_err());
    }

    #[test]
    fn an_empty_file_has_a_copy_too() {
        let (files, _folder) = empty();
        let id = files.begin_copy(PAGE, 0).unwrap().unwrap();
        files.add_to_copy(PAGE, id, b"").unwrap();
        assert_eq!(fs::read(files.place_of(PAGE, id).unwrap()).unwrap(), b"");
    }

    #[test]
    fn copies_never_fill_the_disk() {
        let (files, folder) = empty();
        let free = KEPT_FREE + 10;
        assert!(files.begin_with(free, PAGE, 11).unwrap().is_none());
        assert!(files.begin_with(KEPT_FREE - 1, PAGE, 0).unwrap().is_some());
        let first = files.begin_with(free, PAGE, 6).unwrap().unwrap();
        assert!(files.begin_with(free, PAGE, 5).unwrap().is_none());
        files.add_to_copy(PAGE, first, b"let").unwrap();
        assert!(files.begin_with(free - 3, PAGE, 4).unwrap().is_some());
        assert!(
            files
                .begin_with(u64::MAX, PAGE, u64::MAX)
                .unwrap()
                .is_none()
        );
        assert_eq!(left_in(&folder), 3);
    }

    #[test]
    fn a_page_that_is_gone_leaves_no_copy() {
        let (files, folder) = empty();
        let whole = files.begin_copy(PAGE, 1).unwrap().unwrap();
        files.add_to_copy(PAGE, whole, b"a").unwrap();
        files.begin_copy(PAGE, 2).unwrap().unwrap();
        files.begin_copy("session-1", 2).unwrap().unwrap();
        assert_eq!(left_in(&folder), 3);
        files.forget_shown(PAGE);
        assert_eq!(left_in(&folder), 1, "the other page still has its own");
    }
}
