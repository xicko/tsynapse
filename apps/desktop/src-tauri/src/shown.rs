use std::sync::{Mutex, MutexGuard, PoisonError};

const MOST: usize = 500;

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Card {
    pub name: String,
    pub number: i32,
    pub title: String,
    pub body: String,
}

impl Card {
    fn looks_like(&self, other: &Self) -> bool {
        self.title == other.title && self.body == other.body
    }
}

#[derive(Debug, PartialEq, Eq)]
pub struct Gone {
    pub card: Card,
    pub newer_alike: usize,
}

#[derive(Default)]
struct State {
    last_number: i32,
    cards: Vec<Card>,
}

#[derive(Default)]
pub struct Shown(Mutex<State>);

impl Shown {
    pub fn add(&self, name: Option<String>, title: String, body: String) -> (Card, Option<Gone>) {
        let mut state = self.lock();
        state.last_number = state.last_number.checked_add(1).unwrap_or(1);
        let number = state.last_number;
        let name = name.unwrap_or_else(|| format!("unnamed {number}"));
        let replaced = state.take(&name);
        let card = Card {
            name,
            number,
            title,
            body,
        };
        state.cards.push(card.clone());
        let too_many = state.cards.len().saturating_sub(MOST);
        state.cards.drain(..too_many);
        (card, replaced)
    }

    pub fn take(&self, name: &str) -> Option<Gone> {
        self.lock().take(name)
    }

    pub fn has(&self, card: &Card) -> bool {
        self.lock().cards.contains(card)
    }

    pub fn end(&self, card: &Card) -> bool {
        let cards = &mut self.lock().cards;
        let before = cards.len();
        cards.retain(|one| one != card);
        cards.len() < before
    }

    fn lock(&self) -> MutexGuard<'_, State> {
        self.0.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

impl State {
    fn take(&mut self, name: &str) -> Option<Gone> {
        let place = self.cards.iter().position(|card| card.name == name)?;
        let card = self.cards.remove(place);
        let newer_alike = self.cards[place..]
            .iter()
            .filter(|newer| newer.looks_like(&card))
            .count();
        Some(Gone { card, newer_alike })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn add(shown: &Shown, name: &str, body: &str) -> (Card, Option<Gone>) {
        shown.add(Some(name.into()), "phone".into(), body.into())
    }

    #[test]
    fn a_message_is_known_until_it_is_taken_away() {
        let shown = Shown::default();
        let (card, replaced) = add(&shown, "note:1", "Buy milk");
        assert_eq!(replaced, None);
        assert!(shown.has(&card));
        assert_eq!(shown.take("note:1").unwrap().card, card);
        assert!(!shown.has(&card) && !shown.end(&card));
        assert_eq!(shown.take("note:1"), None);
        assert_eq!(shown.take("note:2"), None);
    }

    #[test]
    fn the_same_name_replaces_the_earlier_message() {
        let shown = Shown::default();
        let (first, _) = add(&shown, "session:1", "Finished");
        let (second, replaced) = add(&shown, "session:1", "Finished");
        assert_eq!(replaced.unwrap().card, first);
        assert!(!shown.end(&first));
        assert!(shown.end(&second));
    }

    #[test]
    fn messages_that_look_alike_are_told_apart_by_their_order() {
        let shown = Shown::default();
        for (name, body) in [("a", "ok"), ("b", "no"), ("c", "ok"), ("d", "ok")] {
            add(&shown, name, body);
        }
        let newer = |name| shown.take(name).unwrap().newer_alike;
        assert_eq!(
            [newer("c"), newer("a"), newer("b"), newer("d")],
            [1, 1, 0, 0]
        );
    }

    #[test]
    fn a_message_without_a_name_replaces_nothing() {
        let shown = Shown::default();
        let (first, _) = shown.add(None, "a".into(), "b".into());
        let (second, replaced) = shown.add(None, "a".into(), "b".into());
        assert_eq!(replaced, None);
        assert!(shown.has(&first) && shown.has(&second));
    }

    #[test]
    fn only_the_newest_ones_are_remembered() {
        let shown = Shown::default();
        let (first, _) = add(&shown, "first", "");
        for number in 0..MOST {
            add(&shown, &number.to_string(), "");
        }
        assert!(!shown.has(&first));
        assert!(shown.take("0").is_some());
    }
}
