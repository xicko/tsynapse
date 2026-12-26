use std::sync::{Arc, Mutex};

use super::{Board, Open, Refusal, Watching, marks};

type Callback = Box<dyn FnMut() + Send>;

#[derive(Default)]
pub struct Content {
    pub formats: Vec<String>,
    pub text: String,
    pub changes_while_read: Option<(Vec<String>, String)>,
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
        Box::new(move || Ok(Box::new(board.clone())))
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
            Some(content.text.clone())
        })
    }

    fn put(&self, text: &str, is_sensitive: bool) -> Result<(), String> {
        self.with(|content| {
            content.formats = marks::of_a_clip(is_sensitive)
                .into_iter()
                .map(|(format, _)| format.to_owned())
                .collect();
            text.clone_into(&mut content.text);
        });
        Ok(())
    }

    fn clear(&self) -> Result<(), String> {
        self.put("", false)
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
