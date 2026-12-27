use std::sync::{Arc, Mutex};

use super::{Board, Item, Open, Refusal, Watching, marks};

type Callback = Box<dyn FnMut() + Send>;

#[derive(Default)]
pub struct Content {
    pub formats: Vec<String>,
    pub text: String,
    pub picture: Vec<u8>,
    pub keeps_its_text: bool,
    pub changes_while_read: Option<(Vec<String>, String)>,
    pub changes_with_picture: Option<(Vec<String>, String)>,
    pub reads: usize,
    pub refusal: Refusal,
    watchers: usize,
    told: Option<Callback>,
}

#[derive(Clone, Default)]
pub struct Fake(Arc<Mutex<Content>>);

struct Watcher(Fake);

impl Watching for Watcher {}

impl Drop for Watcher {
    fn drop(&mut self) {
        self.0.with(|content| content.watchers -= 1);
    }
}

impl Fake {
    pub fn opener(&self) -> Box<Open> {
        let board = self.clone();
        Box::new(move || Ok(Arc::new(board.clone())))
    }

    #[cfg(unix)]
    pub fn is_watched(&self) -> bool {
        self.with(|content| content.watchers > 0)
    }

    pub fn with<Result>(&self, act: impl FnOnce(&mut Content) -> Result) -> Result {
        act(&mut self.0.lock().unwrap())
    }

    pub fn copy(&self, formats: &[&str], text: &str) {
        self.with(|content| {
            content.formats = owned(formats);
            text.clone_into(&mut content.text);
            content.picture.clear();
        });
        self.tell();
    }

    pub fn copy_picture(&self, formats: &[&str], picture: &[u8]) {
        self.with(|content| {
            content.formats = owned(formats);
            content.text.clear();
            picture.clone_into(&mut content.picture);
        });
        self.tell();
    }

    pub fn tell(&self) {
        let mut told = self.with(|content| content.told.take()).unwrap();
        told();
        self.with(|content| content.told = Some(told));
    }

    pub fn there(&self) -> String {
        self.with(|content| content.text.clone())
    }

    pub fn reads(&self) -> usize {
        self.with(|content| content.reads)
    }
}

impl Board for Fake {
    fn refusal(&self) -> Refusal {
        self.with(|content| content.refusal)
    }

    fn formats(&self) -> Vec<String> {
        self.with(|content| content.formats.clone())
    }

    fn content(&self, _: &str) -> Option<Vec<u8>> {
        None
    }

    fn text(&self) -> Option<String> {
        self.with(|content| {
            content.reads += 1;
            if let Some((formats, text)) = content.changes_while_read.take() {
                (content.formats, content.text) = (formats, text);
            }
            (!content.keeps_its_text).then(|| content.text.clone())
        })
    }

    fn picture(&self) -> Option<Vec<u8>> {
        self.with(|content| {
            content.reads += 1;
            if let Some((formats, text)) = content.changes_with_picture.take() {
                (content.formats, content.text) = (formats, text);
            }
            (!content.picture.is_empty()).then(|| content.picture.clone())
        })
    }

    fn put(&self, item: &Item, is_sensitive: bool) -> Result<(), String> {
        let (text, picture) = match item {
            Item::Text(text) => (text.clone(), Vec::new()),
            Item::Picture(picture) => (String::new(), picture.clone()),
        };
        self.with(|content| {
            content.formats = marks::of_a_clip(is_sensitive)
                .into_iter()
                .map(|(format, _)| format.to_owned())
                .collect();
            (content.text, content.picture) = (text, picture);
        });
        Ok(())
    }

    fn clear(&self) -> Result<(), String> {
        self.put(&Item::Text(String::new()), false)
    }

    fn watch(&self, told: Callback) -> Result<Box<dyn Watching>, String> {
        self.with(|content| {
            content.told = Some(told);
            content.watchers += 1;
        });
        Ok(Box::new(Watcher(self.clone())))
    }
}

pub fn owned(formats: &[&str]) -> Vec<String> {
    formats.iter().map(|format| (*format).to_owned()).collect()
}
