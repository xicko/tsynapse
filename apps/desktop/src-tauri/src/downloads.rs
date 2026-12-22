use std::{
    collections::HashMap,
    path::Path,
    sync::{Mutex, PoisonError},
};

use tauri::{AppHandle, Url, webview::DownloadEvent};

use crate::notify::show;

#[derive(Default)]
pub struct Downloads {
    names: Mutex<HashMap<Url, String>>,
}

impl Downloads {
    pub fn follow(&self, app: &AppHandle, event: DownloadEvent<'_>) {
        match event {
            DownloadEvent::Requested { url, destination } => self.begin(url, destination),
            DownloadEvent::Finished { url, success, .. } => {
                let (title, body) = self.finish(&url, success);
                if let Err(error) = show(app, &title, &body) {
                    log::error!("the end of a download could not be shown: {error}");
                }
            }
            _ => {}
        }
    }

    fn begin(&self, url: Url, destination: &Path) {
        if let Some(name) = destination.file_name() {
            self.names
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .insert(url, name.to_string_lossy().into_owned());
        }
    }

    fn finish(&self, url: &Url, success: bool) -> (String, String) {
        let name = self
            .names
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .remove(url)
            .unwrap_or_else(|| "The file".into());
        if success {
            (
                "Download finished".into(),
                format!("{name} is in Downloads"),
            )
        } else {
            ("Download failed".into(), format!("{name} was not saved"))
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_end_of_a_download_names_its_file() {
        let downloads = Downloads::default();
        let one = Url::parse("blob:tauri://localhost/1").unwrap();
        let two = Url::parse("blob:tauri://localhost/2").unwrap();
        downloads.begin(one.clone(), Path::new("/downloads/one.txt"));
        downloads.begin(two.clone(), Path::new("/downloads/two.txt"));
        assert_eq!(downloads.finish(&two, false).1, "two.txt was not saved");
        assert_eq!(downloads.finish(&one, true).1, "one.txt is in Downloads");
        assert_eq!(downloads.finish(&one, true).1, "The file is in Downloads");
    }
}
