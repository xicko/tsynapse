use std::{
    collections::HashSet,
    sync::{Mutex, PoisonError},
    time::{Duration, Instant},
};

const FRESH: Duration = Duration::from_mins(1);
const WHILE_FRESH: Duration = Duration::from_secs(2);
const LATER: Duration = Duration::from_secs(10);
const LASTING: Duration = Duration::from_secs(10);

struct Look {
    at: Instant,
    found: HashSet<String>,
}

#[derive(Default)]
struct State {
    last: Option<Look>,
    messages_last: bool,
}

#[derive(Default)]
pub struct Closing(Mutex<State>);

impl Closing {
    pub fn is_there(
        &self,
        id: &str,
        since: Instant,
        now: Instant,
        look: impl FnOnce() -> Option<HashSet<String>>,
    ) -> bool {
        self.with(|state| {
            let enough = pause(now.saturating_duration_since(since)) / 2;
            let is_recent = |last: &Look| now.saturating_duration_since(last.at) < enough;
            if !state.last.as_ref().is_some_and(is_recent) {
                let Some(found) = look() else { return true };
                state.last = Some(Look { at: now, found });
            }
            let Some(age) = state
                .last
                .as_ref()
                .filter(|last| last.found.contains(id))
                .map(|last| last.at.saturating_duration_since(since))
            else {
                return state.last.as_ref().is_some_and(|last| last.at < since);
            };
            state.messages_last |= age >= LASTING;
            true
        })
    }

    pub fn is_by_hand(&self) -> bool {
        self.with(|state| state.messages_last)
    }

    fn with<T>(&self, act: impl FnOnce(&mut State) -> T) -> T {
        act(&mut self.0.lock().unwrap_or_else(PoisonError::into_inner))
    }
}

pub fn pause(age: Duration) -> Duration {
    if age < FRESH { WHILE_FRESH } else { LATER }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;

    use super::*;

    const SECOND: Duration = Duration::from_secs(1);

    fn center(ids: &[&str]) -> Option<HashSet<String>> {
        Some(ids.iter().map(|id| (*id).to_owned()).collect())
    }

    #[test]
    fn a_message_that_the_system_takes_away_was_not_closed() {
        let closing = Closing::default();
        let start = Instant::now();
        for (id, seconds) in [("a", 2), ("b", 6), ("c", 8)] {
            let seen = start + (seconds - 1) * SECOND;
            assert!(closing.is_there(id, start, seen, || center(&[id])));
            assert!(!closing.is_there(id, start, seen + SECOND, || center(&[])));
            assert!(!closing.is_by_hand(), "{id} was there for {seconds} s");
        }
    }

    #[test]
    fn a_late_look_does_not_make_a_short_message_a_lasting_one() {
        let closing = Closing::default();
        let start = Instant::now();
        assert!(!closing.is_there("a", start, start + 60 * SECOND, || center(&[])));
        assert!(!closing.is_by_hand());
    }

    #[test]
    fn once_a_message_stayed_every_other_one_is_closed_by_hand() {
        let closing = Closing::default();
        let start = Instant::now();
        assert!(closing.is_there("a", start, start + LASTING, || center(&["a", "b"])));
        assert!(closing.is_by_hand());
        let later = start + LASTING + WHILE_FRESH;
        assert!(!closing.is_there("b", start, later, || center(&["a"])));
        assert!(closing.is_by_hand());
    }

    #[test]
    fn a_look_from_before_a_message_says_nothing_about_it() {
        let closing = Closing::default();
        let start = Instant::now();
        assert!(closing.is_there("a", start, start + SECOND, || center(&["a"])));
        let newer = start + SECOND + SECOND / 2;
        let now = newer + SECOND / 4;
        assert!(closing.is_there("b", newer, now, || panic!("this look is recent")));
        assert!(!closing.is_there("b", newer, now + SECOND, || center(&["a"])));
    }

    #[test]
    fn a_center_that_does_not_answer_ends_no_message() {
        let closing = Closing::default();
        let start = Instant::now();
        assert!(closing.is_there("a", start, start + LASTING, || None));
        assert!(!closing.is_by_hand());
    }

    #[test]
    fn many_messages_share_their_looks() {
        let closing = Closing::default();
        let looks = Cell::new(0);
        let ids: Vec<_> = (0..20).map(|number| number.to_string()).collect();
        let begun = Instant::now();
        let since = |place: u32| begun + place * SECOND / 2;
        let old = begun + 2 * FRESH;
        for round in 0..60 {
            for (place, id) in (0..).zip(&ids) {
                let now = old + round * LATER + (since(place) - begun);
                assert!(closing.is_there(id, since(place), now, || {
                    looks.set(looks.get() + 1);
                    Some(ids.iter().cloned().collect())
                }));
            }
        }
        assert!(looks.get() <= 120, "{} looks in 10 minutes", looks.get());
    }
}
