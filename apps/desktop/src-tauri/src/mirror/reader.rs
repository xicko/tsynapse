use std::{collections::HashSet, io::Write};

use serde::Serialize;

const TICKS_PER_MILLISECOND: i64 = 10_000;
const MILLISECONDS_BEFORE_1970: i64 = 11_644_473_600_000;
const MOST_REMEMBERED: usize = 10_000;

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Shown {
    pub id: u32,
    pub created: i64,
    pub app_id: String,
    pub app_name: String,
    pub texts: Vec<String>,
}

impl Shown {
    fn key(&self) -> (u32, i64) {
        (self.id, self.created)
    }
}

pub trait Source {
    fn read(&mut self) -> Result<Vec<Shown>, String>;
}

#[derive(Serialize)]
struct Ready {
    ready: bool,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Report<'a> {
    app_id: &'a str,
    app_name: &'a str,
    texts: &'a [String],
    replaces: bool,
    earlier: bool,
    posted_at: i64,
}

pub fn follow(
    source: &mut impl Source,
    output: &mut impl Write,
    mut goes_on: impl FnMut() -> bool,
) -> Result<(), String> {
    let mut before = in_order(source.read()?);
    let mut known: HashSet<_> = before.iter().map(Shown::key).collect();
    say(output, &Ready { ready: true })?;
    for notification in &before {
        say(output, &Report::earlier(notification))?;
    }
    while goes_on() {
        let shown = in_order(source.read()?);
        for notification in &shown {
            if !known.contains(&notification.key()) {
                let replaces = has_lost_one(&notification.app_id, &before, &shown);
                say(output, &Report::new(notification, replaces))?;
            }
        }
        if known.len() > MOST_REMEMBERED {
            known.clear();
        }
        known.extend(shown.iter().map(Shown::key));
        before = shown;
    }
    Ok(())
}

fn in_order(mut shown: Vec<Shown>) -> Vec<Shown> {
    shown.sort_by_key(|notification| notification.created);
    shown
}

fn has_lost_one(app_id: &str, before: &[Shown], now: &[Shown]) -> bool {
    before
        .iter()
        .filter(|earlier| earlier.app_id == app_id)
        .any(|earlier| now.iter().all(|shown| shown.key() != earlier.key()))
}

impl<'a> Report<'a> {
    fn new(shown: &'a Shown, replaces: bool) -> Self {
        Self {
            app_id: &shown.app_id,
            app_name: &shown.app_name,
            texts: &shown.texts,
            replaces,
            earlier: false,
            posted_at: shown.created / TICKS_PER_MILLISECOND - MILLISECONDS_BEFORE_1970,
        }
    }

    fn earlier(shown: &'a Shown) -> Self {
        Self {
            earlier: true,
            ..Self::new(shown, false)
        }
    }
}

fn say(output: &mut impl Write, line: &impl Serialize) -> Result<(), String> {
    let mut text = serde_json::to_vec(line).map_err(|error| error.to_string())?;
    text.push(b'\n');
    output
        .write_all(&text)
        .and_then(|()| output.flush())
        .map_err(|error| format!("nobody listens any more: {error}"))
}

#[cfg(test)]
mod tests {
    use std::{collections::VecDeque, io};

    use serde_json::{Value, json};

    use super::*;

    const NODE: &str = include_str!("../../../../../server/internal/node/notifications/reader.go");

    struct Script(VecDeque<Result<Vec<Shown>, String>>);

    impl Source for Script {
        fn read(&mut self) -> Result<Vec<Shown>, String> {
            self.0.pop_front().unwrap()
        }
    }

    fn shown(id: u32, title: &str) -> Shown {
        Shown {
            id,
            created: 133_000_000_000_000_000 + i64::from(id) * TICKS_PER_MILLISECOND,
            app_id: "Example.Chat_abc!App".into(),
            app_name: "Chat".into(),
            texts: vec![title.into(), "Hello".into()],
        }
    }

    fn follow_all(reads: Vec<Result<Vec<Shown>, String>>) -> (Result<(), String>, Vec<Value>) {
        let mut script = Script(reads.into());
        let mut pauses = script.0.len();
        let mut output = Vec::new();
        let result = follow(&mut script, &mut output, || {
            pauses -= 1;
            pauses > 0
        });
        let lines = output
            .split(|byte| *byte == b'\n')
            .filter(|line| !line.is_empty())
            .map(|line| serde_json::from_slice(line).unwrap())
            .collect();
        (result, lines)
    }

    fn titles(lines: &[Value], earlier: bool) -> Vec<&str> {
        lines
            .iter()
            .filter(|line| line["earlier"] == earlier)
            .filter_map(|line| line["texts"][0].as_str())
            .collect()
    }

    #[test]
    fn only_what_is_new_is_said_and_only_once() {
        let (result, lines) = follow_all(vec![
            Ok(vec![shown(1, "old")]),
            Ok(vec![shown(1, "old")]),
            Ok(vec![shown(3, "three"), shown(1, "old"), shown(2, "two")]),
            Ok(vec![shown(3, "three")]),
            Ok(Vec::new()),
            Ok(vec![shown(3, "three"), shown(4, "four")]),
        ]);
        result.unwrap();
        assert_eq!(lines[0], json!({ "ready": true }));
        assert_eq!(titles(&lines, false), ["two", "three", "four"]);
    }

    #[test]
    fn what_was_there_before_is_said_once_as_earlier_and_in_order() {
        let (_, lines) = follow_all(vec![
            Ok(vec![shown(2, "two"), shown(1, "one")]),
            Ok(vec![shown(2, "two"), shown(1, "one"), shown(3, "three")]),
        ]);
        assert_eq!(lines[0], json!({ "ready": true }));
        assert_eq!(titles(&lines, true), ["one", "two"]);
        assert_eq!(titles(&lines, false), ["three"]);
    }

    #[test]
    fn an_id_that_is_used_again_is_another_notification() {
        let again = Shown {
            created: shown(1, "").created + 1,
            ..shown(1, "again")
        };
        let (_, lines) = follow_all(vec![Ok(vec![shown(1, "old")]), Ok(vec![again])]);
        assert_eq!(titles(&lines, false), ["again"]);
    }

    #[test]
    fn a_notification_that_took_the_place_of_another_says_so() {
        let other_app = |id, title| Shown {
            app_id: "Example.Loader_abc!App".into(),
            ..shown(id, title)
        };
        let (_, lines) = follow_all(vec![
            Ok(vec![shown(1, "one"), other_app(2, "10 %")]),
            Ok(vec![shown(1, "one"), other_app(3, "20 %")]),
            Ok(vec![shown(1, "one"), other_app(3, "20 %"), shown(4, "two")]),
            Ok(vec![other_app(3, "20 %")]),
            Ok(vec![other_app(3, "20 %"), shown(5, "three")]),
        ]);
        let replaced: Vec<_> = lines
            .iter()
            .filter(|line| line["earlier"] == false)
            .map(|line| (line["texts"][0].as_str(), line["replaces"].as_bool()))
            .collect();
        assert_eq!(
            replaced,
            [
                (Some("20 %"), Some(true)),
                (Some("two"), Some(false)),
                (Some("three"), Some(false)),
            ]
        );
    }

    #[test]
    fn a_notification_is_said_the_way_the_node_reads_it() {
        let (_, lines) = follow_all(vec![Ok(Vec::new()), Ok(vec![shown(5, "Ann")])]);
        assert_eq!(
            lines[1],
            json!({
                "appId": "Example.Chat_abc!App",
                "appName": "Chat",
                "texts": ["Ann", "Hello"],
                "replaces": false,
                "earlier": false,
                "postedAt": 1_655_526_400_005_i64,
            })
        );
        for name in lines
            .iter()
            .flat_map(|line| line.as_object().unwrap().keys())
        {
            assert!(NODE.contains(&format!("`json:\"{name}\"`")), "{name}");
        }
        assert!(NODE.contains(&format!("= \"{}\"", super::super::READ)));
    }

    #[test]
    fn a_refusal_ends_it_with_its_reason() {
        let (refused, lines) = follow_all(vec![Err("not allowed".into())]);
        assert_eq!(refused.unwrap_err(), "not allowed");
        assert!(lines.is_empty(), "it was never ready");
        let (revoked, _) = follow_all(vec![Ok(Vec::new()), Err("no longer".into())]);
        assert_eq!(revoked.unwrap_err(), "no longer");
    }

    #[test]
    fn it_ends_when_nobody_listens() {
        struct Closed;
        impl Write for Closed {
            fn write(&mut self, _: &[u8]) -> io::Result<usize> {
                Err(io::ErrorKind::BrokenPipe.into())
            }
            fn flush(&mut self) -> io::Result<()> {
                Ok(())
            }
        }
        let mut script = Script(vec![Ok(Vec::new())].into());
        assert!(follow(&mut script, &mut Closed, || true).is_err());
    }
}
