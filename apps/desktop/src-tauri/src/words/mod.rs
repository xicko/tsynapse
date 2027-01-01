mod english;
mod mongolian;
mod reason;

use std::sync::{PoisonError, RwLock};

use serde::{Deserialize, Serialize};

pub use self::reason::Reason;
use self::{english::ENGLISH, mongolian::MONGOLIAN};
use crate::error::Error;

static SPOKEN: RwLock<Language> = RwLock::new(Language::English);

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(from = "String")]
pub enum Language {
    #[default]
    #[serde(rename = "en")]
    English,
    #[serde(rename = "mn")]
    Mongolian,
}

impl From<String> for Language {
    fn from(code: String) -> Self {
        if code == "mn" {
            Self::Mongolian
        } else {
            Self::English
        }
    }
}

impl Language {
    pub fn words(self) -> &'static Words {
        match self {
            Self::English => &ENGLISH,
            Self::Mongolian => &MONGOLIAN,
        }
    }
}

pub fn speak(language: Language) {
    *SPOKEN.write().unwrap_or_else(PoisonError::into_inner) = language;
}

pub fn spoken() -> Language {
    *SPOKEN.read().unwrap_or_else(PoisonError::into_inner)
}

pub fn words() -> &'static Words {
    spoken().words()
}

pub struct Words {
    #[cfg(target_os = "macos")]
    pub menu: Menu,
    pub quit: &'static str,
    pub tray: Tray,
    pub copy: &'static str,
    pub cancel: &'static str,
    pub allow: &'static str,
    pub keep_off: &'static str,
    pub wake: Asks,
    pub adb: Asks,
    pub power: Asks,
    pub terminal: Asks,
    pub agents: Asks,
    pub folders: Asks,
    pub explorer: Asks,
    pub mirror: Asks,
    pub paste: Asks,
    pub camera: Asks,
    #[cfg(not(target_os = "linux"))]
    pub looked_at: LookedAt,
    pub folder_for_agents: &'static str,
    pub folder_for_files: &'static str,
    pub leaving: Leaving,
    pub update: Update,
    pub starts_by_itself: Note,
    pub shares_texts: Note,
    pub shares_pictures: Note,
    #[cfg(windows)]
    pub proves_the_mirror: Note,
    pub another_hub: &'static str,
    pub no_longer_offers: fn(&[&str]) -> String,
    pub rights: Rights,
    pub download: Download,
    pub files: &'static str,
    pub reason: fn(Reason) -> &'static str,
    pub problem: fn(&Error) -> String,
}

#[cfg(target_os = "macos")]
pub struct Menu {
    pub about: &'static str,
    pub services: &'static str,
    pub hide: &'static str,
    pub hide_others: &'static str,
    pub show_all: &'static str,
    pub file: &'static str,
    pub close: &'static str,
    pub edit: &'static str,
    pub undo: &'static str,
    pub redo: &'static str,
    pub cut: &'static str,
    pub copy: &'static str,
    pub paste: &'static str,
    pub select_all: &'static str,
    pub view: &'static str,
    pub reload: &'static str,
    pub full_screen: &'static str,
    pub go: &'static str,
    pub window: &'static str,
    pub minimize: &'static str,
    pub zoom: &'static str,
    pub all_to_front: &'static str,
    pub help: &'static str,
}

pub struct Tray {
    pub open: &'static str,
    pub panel: &'static str,
    pub copied: &'static str,
    pub requests: fn(usize) -> String,
}

pub struct Asks {
    pub title: &'static str,
    pub text: fn(&str) -> String,
}

#[cfg(not(target_os = "linux"))]
pub struct LookedAt {
    pub title: &'static str,
    pub looks: fn(&str, Option<&str>) -> String,
    pub stop: &'static str,
}

pub struct Leaving {
    pub quit: Choice,
    pub update: Choice,
    pub reload: Choice,
    pub reload_loses: &'static str,
    pub starts_again: &'static str,
    pub ends: &'static str,
    pub sends: fn(usize) -> String,
    pub downloads: &'static str,
    pub fetches: &'static str,
    pub pages: &'static str,
    pub unchecked: &'static str,
}

pub struct Choice {
    pub title: &'static str,
    pub no: &'static str,
    pub yes: &'static str,
}

pub struct Update {
    pub title: &'static str,
    pub now: &'static str,
    pub later: &'static str,
    pub ready: fn(&str) -> String,
    pub on_hub: fn(&str) -> String,
}

pub struct Note {
    pub title: &'static str,
    pub body: &'static str,
}

pub struct Rights {
    pub receiving: &'static str,
    pub terminal: &'static str,
    pub agents: &'static str,
    pub folders: &'static str,
    pub explorer: &'static str,
    pub mirror: &'static str,
    pub camera: &'static str,
    pub paste: &'static str,
    pub wake: &'static str,
    pub adb: &'static str,
    pub sleep: &'static str,
    pub shutdown: &'static str,
}

pub struct Download {
    pub finished: &'static str,
    pub is_there: fn(&str) -> String,
    pub failed: &'static str,
    pub is_missing: fn(&str) -> String,
    pub unnamed: &'static str,
}

#[cfg(test)]
mod tests {
    use super::*;

    const LANGUAGES: [Language; 2] = [Language::English, Language::Mongolian];

    #[test]
    fn a_language_that_this_version_does_not_know_is_english() {
        for (kept, language) in [
            (r#""en""#, Language::English),
            (r#""mn""#, Language::Mongolian),
            (r#""de""#, Language::English),
            (r#""""#, Language::English),
        ] {
            assert_eq!(serde_json::from_str::<Language>(kept).unwrap(), language);
        }
        for language in LANGUAGES {
            let kept = serde_json::to_string(&language).unwrap();
            assert_eq!(serde_json::from_str::<Language>(&kept).unwrap(), language);
        }
    }

    #[test]
    fn each_question_names_the_hub_in_every_language() {
        for language in LANGUAGES {
            let words = language.words();
            for Asks { title, text } in [
                &words.wake,
                &words.adb,
                &words.power,
                &words.terminal,
                &words.agents,
                &words.folders,
                &words.explorer,
                &words.mirror,
                &words.paste,
                &words.camera,
            ] {
                let text = text("http://hub.test");
                assert!(title.ends_with('?'), "{title}");
                assert!(text.contains("http://hub.test"), "{text}");
                assert!(!text.contains("  "), "{text}");
            }
        }
    }

    #[test]
    fn no_button_has_the_name_of_the_one_beside_it() {
        for language in LANGUAGES {
            let words = language.words();
            for (no, yes) in [
                (words.keep_off, words.allow),
                (words.leaving.quit.no, words.leaving.quit.yes),
                (words.leaving.update.no, words.leaving.update.yes),
                (words.leaving.reload.no, words.leaving.reload.yes),
                (words.update.later, words.update.now),
            ] {
                let names = [no, yes, words.cancel];
                assert!(names[0] != names[1] && names[1] != names[2] && names[0] != names[2]);
            }
        }
    }

    #[test]
    fn a_sentence_counts_and_names_the_version_in_every_language() {
        for language in LANGUAGES {
            let Words { tray, update, .. } = language.words();
            assert!((tray.requests)(12).contains("12"));
            assert!((update.ready)("two").contains("two"));
            assert!((update.on_hub)("two").contains("two"));
        }
    }

    #[test]
    fn a_problem_keeps_its_cause_and_its_numbers_in_every_language() {
        for language in LANGUAGES {
            let Words {
                problem, download, ..
            } = language.words();
            assert!(problem(&Error::JustRefused(42)).contains("42"));
            let refused = Error::Settings(std::io::Error::other("the disk is full"));
            assert!(problem(&refused).ends_with(": the disk is full"));
            assert!((download.is_there)("one.txt").contains("one.txt"));
            assert!((download.is_missing)("one.txt").contains("one.txt"));
        }
    }

    #[test]
    fn what_another_hub_may_not_do_is_named_in_every_language() {
        for language in LANGUAGES {
            let Words {
                rights,
                no_longer_offers,
                ..
            } = language.words();
            let names = [rights.terminal, rights.wake, rights.shutdown];
            for some in [&names[..], &names[..1]] {
                let text = no_longer_offers(some);
                assert!(some.iter().all(|name| text.contains(name)), "{text}");
            }
        }
    }

    #[test]
    fn the_log_stays_english() {
        assert_eq!(Reason::WindowOpen.to_string(), "the window is open");
        assert_eq!(
            Error::Mirror(Reason::WindowOpen).to_string(),
            "the window is open"
        );
        let said = (Language::Mongolian.words().problem)(&Error::Mirror(Reason::WindowOpen));
        assert_eq!(said, "цонх нээлттэй байна");
    }
}
