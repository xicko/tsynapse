mod copies;

use std::{
    collections::{HashMap, VecDeque},
    ffi::OsStr,
    fs::{self, File, Metadata},
    io::{self, Read, Seek, SeekFrom},
    mem,
    path::{Path, PathBuf},
    sync::{Mutex, MutexGuard, PoisonError},
    time::SystemTime,
};

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, WebviewWindow, async_runtime::channel};
use tauri_plugin_dialog::{DialogExt, FilePath};

use self::copies::Copy;
use crate::{
    errand::Errands,
    error::{Error, Result},
    window,
    words::words,
};

pub const SEND: &str = "--send";
const ERRAND: &str = "files to send";
const LEFT_BY_SYSTEMS: [&str; 3] = [".DS_Store", "Thumbs.db", "desktop.ini"];

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct FileToSend {
    id: u32,
    name: String,
    folder: Option<String>,
    media_type: Option<&'static str>,
    size_bytes: u64,
}

#[derive(Debug, Serialize)]
pub struct Chosen {
    files: Vec<FileToSend>,
    count: usize,
    unread: Option<String>,
}

#[derive(Clone, Copy, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Kind {
    File,
    Files,
    Folder,
}

#[derive(Clone, Copy)]
pub struct Limits {
    pub most: usize,
    pub most_counted: usize,
}

#[derive(Clone)]
struct Place {
    path: PathBuf,
    folder: Option<String>,
    size: u64,
    changed: Option<SystemTime>,
}

struct Shown {
    page: String,
    place: Place,
}

#[derive(Default)]
struct State {
    waiting: Vec<PathBuf>,
    shown: HashMap<u32, Shown>,
    copies: HashMap<u32, Copy>,
    last: u32,
}

#[derive(Default)]
pub struct ToSend {
    state: Mutex<State>,
    folder_of_copies: PathBuf,
}

pub fn named_in(
    arguments: impl IntoIterator<Item = impl AsRef<OsStr>>,
    folder: &Path,
) -> Vec<PathBuf> {
    let mut arguments = arguments.into_iter().skip(1);
    if arguments
        .next()
        .is_none_or(|first| first.as_ref() != OsStr::new(SEND))
    {
        return Vec::new();
    }
    arguments.map(|path| folder.join(path.as_ref())).collect()
}

pub fn named_at_start(
    arguments: impl IntoIterator<Item = impl AsRef<OsStr>>,
    folder: &Path,
    after_an_update: bool,
) -> Vec<PathBuf> {
    if after_an_update {
        return Vec::new();
    }
    named_in(arguments, folder)
}

pub fn offer(app: &AppHandle, paths: Vec<PathBuf>) {
    let Some(files) = app.try_state::<ToSend>().filter(|_| !paths.is_empty()) else {
        return;
    };
    files.add(paths);
    app.state::<Errands>().send(ERRAND);
    window::show(app);
}

pub async fn ask(window: &WebviewWindow, kind: Kind) -> Result<Vec<PathBuf>> {
    let (sender, mut answers) = channel(1);
    let dialog = window.dialog().file().set_parent(window);
    match kind {
        Kind::File => dialog.pick_file(move |file| {
            let _ = sender.try_send(file.into_iter().collect());
        }),
        Kind::Files => dialog.pick_files(move |files| {
            let _ = sender.try_send(files.unwrap_or_default());
        }),
        Kind::Folder => dialog.pick_folder(move |folder| {
            let _ = sender.try_send(folder.into_iter().collect());
        }),
    }
    let chosen: Vec<FilePath> = answers.recv().await.unwrap_or_default();
    let paths = chosen.into_iter().map(FilePath::into_path);
    paths
        .collect::<std::result::Result<_, _>>()
        .map_err(|error| Error::FileToSend(io::Error::other(error)))
}

impl ToSend {
    fn add(&self, paths: Vec<PathBuf>) {
        self.state().waiting.extend(paths);
    }

    pub fn take(&self, page: &str, limits: Limits) -> Option<Chosen> {
        let paths = mem::take(&mut self.state().waiting);
        (!paths.is_empty()).then(|| self.show(page, paths, limits))
    }

    pub fn show(&self, page: &str, paths: Vec<PathBuf>, limits: Limits) -> Chosen {
        let Sight {
            places,
            count,
            unread,
        } = look_at(paths, limits);
        let mut state = self.state();
        let shown = places.into_iter().map(|place| state.show(page, place));
        let files = shown.collect();
        Chosen {
            files,
            count,
            unread,
        }
    }

    pub fn place_of(&self, page: &str, id: u32) -> Result<PathBuf> {
        let place = self.place(page, id)?;
        place.open()?;
        Ok(place.path)
    }

    pub fn read(&self, page: &str, id: u32, start: u64, end: u64) -> Result<Vec<u8>> {
        let place = self.place(page, id)?;
        let file = place.open()?;
        place.read(file, start, end).map_err(Error::FileToSend)
    }

    fn place(&self, page: &str, id: u32) -> Result<Place> {
        let state = self.state();
        let shown = state.shown.get(&id).filter(|shown| shown.page == page);
        let place = shown.map(|shown| shown.place.clone());
        place.ok_or_else(|| Error::FileToSend(io::ErrorKind::NotFound.into()))
    }

    pub fn forget(&self, page: &str, ids: &[u32]) {
        self.forget_those(page, |id| ids.contains(id));
    }

    pub fn forget_shown(&self, page: &str) {
        self.forget_those(page, |_| true);
    }

    fn forget_those(&self, page: &str, is_named: impl Fn(&u32) -> bool) {
        let mut state = self.state();
        state
            .shown
            .retain(|id, shown| shown.page != page || !is_named(id));
        state
            .copies
            .retain(|id, copy| copy.page != page || !is_named(id));
    }

    fn state(&self) -> MutexGuard<'_, State> {
        self.state.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

impl State {
    fn show(&mut self, page: &str, place: Place) -> FileToSend {
        self.last += 1;
        let file = FileToSend {
            id: self.last,
            name: name_of(&place.path),
            folder: place.folder.clone(),
            media_type: mime_guess::from_path(&place.path).first_raw(),
            size_bytes: place.size,
        };
        let page = page.to_owned();
        self.shown.insert(file.id, Shown { page, place });
        file
    }
}

impl Place {
    fn new(path: PathBuf, folder: Option<String>, about: &Metadata) -> Self {
        Self {
            path,
            folder,
            size: about.len(),
            changed: about.modified().ok(),
        }
    }

    fn open(&self) -> Result<File> {
        let file = File::open(&self.path).map_err(Error::FileToSend)?;
        let about = file.metadata().map_err(Error::FileToSend)?;
        if about.len() != self.size || about.modified().ok() != self.changed {
            return Err(Error::FileChanged);
        }
        Ok(file)
    }

    fn read(&self, mut file: File, start: u64, end: u64) -> io::Result<Vec<u8>> {
        let length = end.min(self.size).saturating_sub(start);
        let mut piece = Vec::with_capacity(usize::try_from(length).unwrap_or_default());
        file.seek(SeekFrom::Start(start))?;
        file.take(length).read_to_end(&mut piece)?;
        Ok(piece)
    }
}

#[derive(Default)]
struct Sight {
    places: Vec<Place>,
    count: usize,
    unread: Option<String>,
}

impl Sight {
    fn miss(&mut self, path: &Path) {
        log::warn!("something that was chosen in the file manager could not be read");
        self.unread.get_or_insert_with(|| name_of(path));
    }
}

fn look_at(paths: Vec<PathBuf>, limits: Limits) -> Sight {
    let mut seen = Sight::default();
    let mut folders = VecDeque::new();
    for path in paths {
        match fs::metadata(&path) {
            Ok(about) if about.is_dir() => folders.push_back((name_of(&path), path)),
            Ok(about) if about.is_file() => seen.places.push(Place::new(path, None, &about)),
            _ => seen.miss(&path),
        }
    }
    let single = seen.places.len();
    seen.count = single;
    look_into(folders, limits, &mut seen);
    if seen.count > limits.most {
        seen.places
            .truncate(if single > limits.most { 0 } else { single });
    }
    seen
}

fn look_into(mut folders: VecDeque<(String, PathBuf)>, limits: Limits, seen: &mut Sight) {
    while let Some((folder, path)) = folders.pop_front() {
        let Ok(entries) = fs::read_dir(&path) else {
            seen.miss(&path);
            continue;
        };
        for entry in entries.flatten() {
            let path = entry.path();
            let Ok(kind) = entry.file_type() else {
                seen.miss(&path);
                continue;
            };
            if kind.is_dir() {
                folders.push_back((format!("{folder}/{}", name_of(&path)), path));
                continue;
            }
            if !kind.is_file()
                || LEFT_BY_SYSTEMS
                    .iter()
                    .any(|name| entry.file_name() == *name)
            {
                continue;
            }
            seen.count += 1;
            if seen.count > limits.most_counted {
                return;
            }
            if seen.count > limits.most {
                continue;
            }
            match entry.metadata() {
                Ok(about) => seen
                    .places
                    .push(Place::new(path, Some(folder.clone()), &about)),
                Err(_) => seen.miss(&path),
            }
        }
    }
}

fn name_of(path: &Path) -> String {
    path.file_name().map_or_else(
        || words().files.into(),
        |name| name.to_string_lossy().into(),
    )
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use tempfile::{TempDir, tempdir};

    use super::*;
    use crate::comeback::Comeback;

    const PAGE: &str = "main";
    const ROOMY: Limits = Limits {
        most: 500,
        most_counted: 10_000,
    };

    fn folder_with(files: &[&str]) -> TempDir {
        let folder = tempdir().unwrap();
        for file in files {
            let path = folder.path().join(file);
            fs::create_dir_all(path.parent().unwrap()).unwrap();
            fs::write(path, file).unwrap();
        }
        folder
    }

    fn choose(folder: &TempDir, names: &[&str], limits: Limits) -> (ToSend, Chosen) {
        let files = ToSend::default();
        files.add(names.iter().map(|name| folder.path().join(name)).collect());
        let chosen = files.take(PAGE, limits).unwrap();
        (files, chosen)
    }

    fn places(chosen: &Chosen) -> Vec<String> {
        let place = |file: &FileToSend| match &file.folder {
            Some(folder) => format!("{folder}/{}", file.name),
            None => file.name.clone(),
        };
        let mut places: Vec<_> = chosen.files.iter().map(place).collect();
        places.sort();
        places
    }

    #[test]
    fn only_what_follows_the_word_is_sent() {
        let named = |arguments: &[&str]| named_in(arguments, Path::new("/work"));
        assert_eq!(
            named(&["tsynapse", "--send", "/a/one.txt", "two.txt", "--hidden"]),
            ["/a/one.txt", "/work/two.txt", "/work/--hidden"].map(PathBuf::from)
        );
        for other in [
            &["tsynapse"][..],
            &["tsynapse", "/a/one.txt"],
            &["tsynapse", "--hidden", "--send", "/a/one.txt"],
            &["tsynapse", "--send"],
        ] {
            assert!(named(other).is_empty(), "{other:?}");
        }
    }

    #[test]
    fn an_update_that_starts_the_app_with_the_same_words_sends_nothing_again() {
        let folder = tempdir().unwrap();
        let comeback = Comeback::new(folder.path());
        let start = || named_at_start(["tsynapse", SEND, "a.txt"], Path::new("/"), comeback.take());
        assert_eq!(start(), [Path::new("/a.txt")]);
        comeback.plan().unwrap();
        assert!(start().is_empty());
        assert_eq!(start(), [Path::new("/a.txt")]);
    }

    #[test]
    fn a_folder_keeps_its_structure() {
        let folder = folder_with(&["a.jpg", "trip/b.jpg", "trip/day/c.txt", "trip/.DS_Store"]);
        let (files, chosen) = choose(&folder, &["a.jpg", "trip"], ROOMY);
        assert_eq!(places(&chosen), ["a.jpg", "trip/b.jpg", "trip/day/c.txt"]);
        assert_eq!((chosen.count, &chosen.unread), (3, &None));
        let photo = &chosen.files[0];
        assert_eq!(
            (photo.media_type, photo.size_bytes),
            (Some("image/jpeg"), 5)
        );
        assert!(
            files.take(PAGE, ROOMY).is_none(),
            "nothing is offered twice"
        );
    }

    #[test]
    fn what_is_sent_one_after_the_other_waits_together() {
        let folder = folder_with(&["a.txt", "b.txt"]);
        let files = ToSend::default();
        files.add(vec![folder.path().join("a.txt")]);
        files.add(vec![folder.path().join("b.txt")]);
        assert_eq!(
            places(&files.take(PAGE, ROOMY).unwrap()),
            ["a.txt", "b.txt"]
        );
    }

    #[test]
    fn too_many_are_counted_and_the_single_ones_stay() {
        let folder = folder_with(&["one", "two", "trip/a", "trip/b", "trip/c", "trip/d"]);
        let limits = |most, most_counted| Limits { most, most_counted };
        let (_, chosen) = choose(&folder, &["one", "two", "trip"], limits(5, 100));
        assert_eq!((places(&chosen).len(), chosen.count), (2, 6));
        let (_, chosen) = choose(&folder, &["one", "two", "trip"], limits(1, 100));
        assert_eq!((places(&chosen).len(), chosen.count), (0, 6));
        let (_, chosen) = choose(&folder, &["trip"], limits(1, 2));
        assert_eq!(chosen.count, 3, "it stops to count");
    }

    #[test]
    fn what_cannot_be_read_is_named_and_the_rest_goes() {
        let folder = folder_with(&["a.txt"]);
        let (_, chosen) = choose(&folder, &["gone.txt", "a.txt"], ROOMY);
        assert_eq!(places(&chosen), ["a.txt"]);
        assert_eq!(chosen.unread.as_deref(), Some("gone.txt"));
    }

    #[cfg(unix)]
    #[test]
    fn a_link_inside_a_folder_leads_nowhere() {
        let elsewhere = folder_with(&["secret"]);
        let folder = folder_with(&["trip/a.txt"]);
        for (name, target) in [("file", "secret"), ("folder", "")] {
            let link = folder.path().join("trip").join(name);
            std::os::unix::fs::symlink(elsewhere.path().join(target), link).unwrap();
        }
        let (_, chosen) = choose(&folder, &["trip"], ROOMY);
        assert_eq!(places(&chosen), ["trip/a.txt"]);
    }

    #[test]
    fn the_page_reads_pieces_only_of_what_it_was_shown() {
        let folder = folder_with(&["letters.txt", "other.txt"]);
        let (files, chosen) = choose(&folder, &["letters.txt"], ROOMY);
        let id = chosen.files[0].id;
        assert_eq!(files.read(PAGE, id, 0, 7).unwrap(), b"letters");
        assert_eq!(files.read(PAGE, id, 7, u64::MAX).unwrap(), b".txt");
        assert_eq!(files.read(PAGE, id, 90, 95).unwrap(), b"");
        assert!(files.read(PAGE, id + 1, 0, 7).is_err());
        files.forget(PAGE, &[id]);
        assert!(files.read(PAGE, id, 0, 7).is_err());
    }

    #[test]
    fn a_page_has_no_say_over_the_files_of_another() {
        let folder = folder_with(&["letters.txt"]);
        let (files, chosen) = choose(&folder, &["letters.txt"], ROOMY);
        let id = chosen.files[0].id;
        assert!(files.read("session-1", id, 0, 7).is_err());
        assert!(files.place_of("session-1", id).is_err());
        files.forget("session-1", &[id]);
        assert_eq!(files.read(PAGE, id, 0, 7).unwrap(), b"letters");
    }

    #[test]
    fn a_file_is_handed_over_only_as_it_was_shown() {
        let folder = folder_with(&["letters.txt"]);
        let path = folder.path().join("letters.txt");
        let (files, chosen) = choose(&folder, &["letters.txt"], ROOMY);
        let id = chosen.files[0].id;
        assert_eq!(files.place_of(PAGE, id).unwrap(), path);
        assert!(files.place_of(PAGE, id + 1).is_err());
        fs::write(&path, "other letters").unwrap();
        assert!(matches!(files.place_of(PAGE, id), Err(Error::FileChanged)));
    }

    #[test]
    fn what_is_chosen_here_leaves_what_waits_from_the_file_manager() {
        let folder = folder_with(&["a.txt", "b.txt"]);
        let files = ToSend::default();
        files.add(vec![folder.path().join("a.txt")]);
        let chosen = files.show(PAGE, vec![folder.path().join("b.txt")], ROOMY);
        assert_eq!(places(&chosen), ["b.txt"]);
        assert_eq!(places(&files.take(PAGE, ROOMY).unwrap()), ["a.txt"]);
    }

    #[test]
    fn a_file_that_changed_is_not_read_on() {
        let folder = folder_with(&["log.txt"]);
        let (files, chosen) = choose(&folder, &["log.txt"], ROOMY);
        let id = chosen.files[0].id;
        let file = File::options()
            .write(true)
            .open(folder.path().join("log.txt"))
            .unwrap();
        file.set_modified(SystemTime::now() + Duration::from_secs(60))
            .unwrap();
        assert!(matches!(
            files.read(PAGE, id, 0, 3),
            Err(Error::FileChanged)
        ));
    }

    #[test]
    fn a_closed_page_leaves_what_another_has_and_what_nobody_has_seen_yet() {
        let folder = folder_with(&["a.txt", "b.txt"]);
        let (files, chosen) = choose(&folder, &["a.txt"], ROOMY);
        let beside = files.show("session-1", vec![folder.path().join("a.txt")], ROOMY);
        files.add(vec![folder.path().join("b.txt")]);
        files.forget_shown(PAGE);
        assert!(files.read(PAGE, chosen.files[0].id, 0, 1).is_err());
        assert_eq!(
            files.read("session-1", beside.files[0].id, 0, 1).unwrap(),
            b"a"
        );
        assert_eq!(places(&files.take(PAGE, ROOMY).unwrap()), ["b.txt"]);
    }
}
