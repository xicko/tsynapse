use std::{
    ops::Range,
    sync::{Mutex, PoisonError},
    time::{Duration, Instant},
};

const UNCONFIRMED: Range<Duration> = Duration::from_secs(2)..Duration::from_secs(3);
const LASTING: Duration = Duration::from_secs(10);

#[derive(Default)]
struct State {
    waiting: Vec<Instant>,
    messages_last: bool,
}

#[derive(Default)]
pub struct Closing(Mutex<State>);

impl Closing {
    pub fn begin(&self, now: Instant) {
        self.with(|state| state.waiting.push(now));
    }

    pub fn is_by_hand(&self, since: Instant, now: Instant) -> bool {
        self.with(|state| {
            let lasted = |start: Instant| now.saturating_duration_since(start);
            state.messages_last |= state.waiting.iter().any(|start| lasted(*start) >= LASTING);
            if let Some(place) = state.waiting.iter().position(|start| *start == since) {
                state.waiting.swap_remove(place);
            }
            state.messages_last && !UNCONFIRMED.contains(&lasted(since))
        })
    }

    fn with<T>(&self, act: impl FnOnce(&mut State) -> T) -> T {
        act(&mut self.0.lock().unwrap_or_else(PoisonError::into_inner))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn shown_for(closing: &Closing, now: Instant, milliseconds: u64) -> bool {
        closing.begin(now);
        closing.is_by_hand(now, now + Duration::from_millis(milliseconds))
    }

    #[test]
    fn a_message_that_the_system_takes_away_was_not_closed() {
        let closing = Closing::default();
        let now = Instant::now();
        assert!(!shown_for(&closing, now, 2_100));
        assert!(!shown_for(&closing, now, 5_500));
        assert!(!shown_for(&closing, now, 9_900));
    }

    #[test]
    fn once_a_message_stayed_every_other_one_is_closed_by_hand() {
        let closing = Closing::default();
        let now = Instant::now();
        assert!(!shown_for(&closing, now, 1_000));
        assert!(shown_for(&closing, now, 60_000));
        assert!(shown_for(&closing, now, 1_000));
        assert!(shown_for(&closing, now, 5_500));
        assert!(!shown_for(&closing, now, 2_100));
    }

    #[test]
    fn a_message_that_ended_at_once_proves_nothing_later() {
        let closing = Closing::default();
        let now = Instant::now();
        assert!(!shown_for(&closing, now, 0));
        let later = now + 2 * LASTING;
        assert!(!shown_for(&closing, later, 1_000));
    }

    #[test]
    fn a_message_that_is_still_there_is_proof_enough() {
        let closing = Closing::default();
        let now = Instant::now();
        closing.begin(now);
        let later = now + LASTING;
        assert!(shown_for(&closing, later, 1_000));
    }
}
