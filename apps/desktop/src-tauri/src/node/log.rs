use serde::Deserialize;

use super::{Missing, Report, Status};
use crate::text::shorten;

const LINKED: &str = "linked to the hub";
const LINK_DOWN: &str = "the hub link is down";
const CAPABILITY_OFF: &str = "a capability is off";
const LONGEST_REASON: usize = 300;
const LONGEST_LINE: usize = 1000;

#[derive(Default, Deserialize)]
#[serde(default)]
struct Entry {
    level: String,
    msg: String,
    capability: String,
    reason: String,
    device: String,
    capabilities: Vec<String>,
}

#[derive(Default)]
pub struct Reader {
    pub report: Report,
    last_words: Option<String>,
    in_plain_text: bool,
}

impl Reader {
    pub fn read(&mut self, line: &str) -> bool {
        let Ok(entry) = serde_json::from_str::<Entry>(line) else {
            self.read_plain(line.trim());
            return false;
        };
        self.in_plain_text = false;
        let line = shorten(line, LONGEST_LINE);
        if entry.level == "INFO" {
            ::log::info!("node: {line}");
        } else {
            ::log::warn!("node: {line}");
        }
        match entry.msg.as_str() {
            LINKED => {
                self.report.status = Status::Linked {
                    device: entry.device,
                    capabilities: entry.capabilities,
                };
            }
            LINK_DOWN => {
                self.report.status = Status::Unlinked {
                    reason: shorten(&entry.reason, LONGEST_REASON),
                };
            }
            CAPABILITY_OFF => self.report.missing.push(Missing {
                capability: entry.capability,
                reason: shorten(&entry.reason, LONGEST_REASON),
            }),
            _ => return false,
        }
        true
    }

    fn read_plain(&mut self, text: &str) {
        if text.is_empty() {
            return;
        }
        ::log::error!("node: {}", shorten(text, LONGEST_LINE));
        if !self.in_plain_text {
            self.in_plain_text = true;
            self.last_words = Some(shorten(text, LONGEST_REASON));
        }
    }

    pub fn last_words(self) -> Option<String> {
        self.last_words
    }
}

#[cfg(test)]
mod tests {
    use std::sync::{Mutex, Once, PoisonError};

    use ::log::{LevelFilter, Log, Metadata, Record, set_logger, set_max_level};

    use super::*;

    struct Written(Mutex<Vec<String>>);

    static WRITTEN: Written = Written(Mutex::new(Vec::new()));
    static LISTEN: Once = Once::new();

    impl Log for Written {
        fn enabled(&self, _: &Metadata<'_>) -> bool {
            true
        }

        fn log(&self, record: &Record<'_>) {
            self.0
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .push(record.args().to_string());
        }

        fn flush(&self) {}
    }

    fn written(line: &str, words: &str) -> String {
        LISTEN.call_once(|| {
            set_logger(&WRITTEN).unwrap();
            set_max_level(LevelFilter::Info);
        });
        Reader::default().read(line);
        let lines = WRITTEN.0.lock().unwrap_or_else(PoisonError::into_inner);
        lines
            .iter()
            .find(|line| line.contains(words))
            .cloned()
            .unwrap()
    }

    const NODE: &str = include_str!("../../../../../server/internal/node/node.go");

    #[test]
    fn the_node_still_says_what_is_read_here() {
        for words in [
            format!("\"{LINKED}\", \"device\", device, \"capabilities\", "),
            format!("\"{LINK_DOWN}\", \"retry\", delay, \"reason\", "),
            format!("\"{CAPABILITY_OFF}\", \"capability\", executor.Capability(), \"reason\", "),
        ] {
            assert!(NODE.contains(&words), "{words}");
        }
    }

    #[test]
    fn the_state_follows_the_log() {
        let mut reader = Reader::default();
        assert!(reader.read(
            r#"{"level":"WARN","msg":"a capability is off","capability":"adb","reason":"adb was not found"}"#
        ));
        assert!(
            reader.read(r#"{"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL","capabilities":["wake"]}"#)
        );
        let linked = Status::Linked {
            device: "nHUB1CNTRL".into(),
            capabilities: vec!["wake".into()],
        };
        assert_eq!(reader.report.status, linked);
        assert!(!reader.read(r#"{"level":"INFO","msg":"something else","reason":"no"}"#));
        assert_eq!(reader.report.status, linked);
        assert!(reader.read(
            r#"{"level":"WARN","msg":"the hub link is down","retry":1000000000,"reason":"closed"}"#
        ));
        let unlinked = Status::Unlinked {
            reason: "closed".into(),
        };
        assert_eq!(reader.report.status, unlinked);
        assert_eq!(reader.report.missing[0].capability, "adb");
    }

    #[test]
    fn a_line_that_is_not_a_log_entry_explains_the_end() {
        let mut reader = Reader::default();
        for line in ["tsyn: read the settings", "", "  ", "{\"msg\":\"bye\"}"] {
            assert!(!reader.read(line));
        }
        assert_eq!(
            reader.last_words().as_deref(),
            Some("tsyn: read the settings")
        );
    }

    #[test]
    fn a_crash_is_explained_by_its_first_line() {
        let mut reader = Reader::default();
        for line in [
            "a warning from long ago",
            r#"{"level":"INFO","msg":"linked to the hub"}"#,
            "panic: the battery exploded",
            "",
            "goroutine 1 [running]:",
            "main.main()",
            "\t/src/main.go:4 +0x2c",
        ] {
            reader.read(line);
        }
        assert_eq!(
            reader.last_words().as_deref(),
            Some("panic: the battery exploded")
        );
    }

    #[test]
    fn the_log_keeps_the_cause_of_an_error() {
        let line = r#"{"level":"ERROR","msg":"start a shell","error":"fork/exec /bin/zsh: too many processes"}"#;
        let written = written(line, "start a shell");
        assert!(written.contains("fork/exec /bin/zsh: too many processes"));
    }

    #[test]
    fn one_line_cannot_fill_the_log() {
        let flood = "a".repeat(1 << 20);
        let entry = format!(r#"{{"level":"WARN","msg":"flood one","reason":"{flood}"}}"#);
        for (line, words) in [
            (entry, "flood one"),
            (format!("flood two {flood}"), "flood two"),
        ] {
            assert!(written(&line, words).chars().count() < LONGEST_LINE + 10);
        }
    }
}
