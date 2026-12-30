#![expect(
    deprecated,
    reason = "The new notification center of macOS wants an app that is signed by a known developer"
)]

use std::{
    collections::{BTreeMap, HashSet},
    sync::{
        LazyLock, Mutex, MutexGuard, PoisonError,
        mpsc::{self, Receiver, Sender},
    },
    time::{Duration, Instant},
};

use objc2::{
    define_class, extern_class, extern_methods,
    rc::{Retained, autoreleasepool},
    runtime::NSObject,
};
use objc2_foundation::{
    NSArray, NSNumber, NSString, NSUUID, NSUserNotification, NSUserNotificationActivationType,
};

use crate::{
    closing::{Closing, pause},
    shown::Card,
};

const ARRIVAL: Duration = Duration::from_secs(2);
const LAST_WORD: Duration = Duration::from_millis(500);
const BUTTONS_WITHOUT_POINTER: &str = "_showsButtons";

static THIS_START: LazyLock<String> = LazyLock::new(new_id);
static WAITING: Mutex<BTreeMap<String, Sender<News>>> = Mutex::new(BTreeMap::new());

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum End {
    Button,
    Opened,
    Refused,
    Removed,
    Nothing,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum News {
    Arrived,
    Ended(End),
}

pub struct Message<'a> {
    pub id: String,
    pub title: &'a str,
    pub body: &'a str,
    pub button: Option<&'a str>,
    pub refusal: Option<&'a str>,
}

impl<'a> Message<'a> {
    pub fn new(title: &'a str, body: &'a str) -> Self {
        Self {
            id: new_id(),
            title,
            body,
            button: None,
            refusal: None,
        }
    }

    pub fn of(card: &'a Card) -> Self {
        Self {
            id: id_of(card),
            ..Self::new(&card.title, &card.body)
        }
    }
}

define_class!(
    #[unsafe(super(NSObject))]
    struct Listener;

    impl Listener {
        #[unsafe(method(userNotificationCenter:didDeliverNotification:))]
        fn arrived(&self, _: &Center, message: &NSUserNotification) {
            tell(message, News::Arrived);
        }

        #[unsafe(method(userNotificationCenter:didActivateNotification:))]
        fn activated(&self, center: &Center, message: &NSUserNotification) {
            tell(message, News::Ended(meaning_of(message.activationType())));
            center.remove(message);
        }

        #[unsafe(method(userNotificationCenter:didDismissAlert:))]
        fn refused(&self, center: &Center, message: &NSUserNotification) {
            tell(message, News::Ended(End::Refused));
            center.remove(message);
        }
    }
);

impl Listener {
    extern_methods!(
        #[unsafe(method(new))]
        fn new() -> Retained<Self>;
    );
}

extern_class!(
    #[unsafe(super(NSObject))]
    #[name = "NSUserNotificationCenter"]
    struct Center;
);

impl Center {
    extern_methods!(
        #[unsafe(method(defaultUserNotificationCenter))]
        fn of_this_app() -> Option<Retained<Self>>;

        #[unsafe(method(setDelegate:))]
        fn tell_to(&self, listener: Option<&Listener>);

        #[unsafe(method(deliverNotification:))]
        fn deliver(&self, message: &NSUserNotification);

        #[unsafe(method(deliveredNotifications))]
        fn delivered(&self) -> Option<Retained<NSArray<NSUserNotification>>>;

        #[unsafe(method(removeDeliveredNotification:))]
        fn remove(&self, message: &NSUserNotification);
    );
}

extern_class!(
    #[unsafe(super(NSObject))]
    #[name = "NSUserNotification"]
    struct MessageWithButtons;
);

impl MessageWithButtons {
    extern_methods!(
        #[unsafe(method(setValue:forKey:))]
        fn set(&self, value: Option<&NSNumber>, key: &NSString);
    );
}

pub fn listen() {
    if let Some(center) = Center::of_this_app() {
        let listener = Listener::new();
        center.tell_to(Some(&listener));
        let _ = Retained::into_raw(listener);
    }
}

pub fn deliver(message: &Message<'_>) {
    let Some(center) = Center::of_this_app() else {
        return;
    };
    let one = NSUserNotification::new();
    one.setIdentifier(Some(&NSString::from_str(&message.id)));
    one.setTitle(Some(&NSString::from_str(message.title)));
    one.setInformativeText(Some(&NSString::from_str(message.body)));
    one.setHasActionButton(message.button.is_some());
    if let Some(button) = message.button {
        one.setActionButtonTitle(&NSString::from_str(button));
    }
    if let Some(refusal) = message.refusal {
        one.setOtherButtonTitle(&NSString::from_str(refusal));
        if let Ok(one) = one.clone().downcast::<MessageWithButtons>() {
            let key = NSString::from_str(BUTTONS_WITHOUT_POINTER);
            one.set(Some(&NSNumber::new_bool(true)), &key);
        }
    }
    center.deliver(&one);
}

pub fn ask(message: &Message<'_>, closing: &Closing) -> End {
    let (sender, news) = mpsc::channel();
    waiting().insert(message.id.clone(), sender);
    autoreleasepool(|_| deliver(message));
    let end = wait(&message.id, &news, closing);
    waiting().remove(&message.id);
    end
}

fn wait(id: &str, news: &Receiver<News>, closing: &Closing) -> End {
    match news.recv_timeout(ARRIVAL) {
        Ok(News::Arrived) => {}
        Ok(News::Ended(end)) => return end,
        Err(_) => return End::Nothing,
    }
    let since = Instant::now();
    loop {
        match news.recv_timeout(pause(since.elapsed())) {
            Ok(News::Arrived) => {}
            Ok(News::Ended(end)) => return end,
            Err(_) if closing.is_there(id, since, Instant::now(), delivered) => {}
            Err(_) => return last_word(news),
        }
    }
}

fn last_word(news: &Receiver<News>) -> End {
    match news.recv_timeout(LAST_WORD) {
        Ok(News::Ended(end)) => end,
        _ => End::Removed,
    }
}

fn delivered() -> Option<HashSet<String>> {
    autoreleasepool(|_| {
        let all = Center::of_this_app()?.delivered()?;
        Some(all.iter().filter_map(|one| id_in(&one)).collect())
    })
}

pub fn remove(card: &Card) {
    let id = id_of(card);
    if let Some(sender) = waiting().remove(&id) {
        let _ = sender.send(News::Ended(End::Nothing));
    }
    let Some(center) = Center::of_this_app() else {
        return;
    };
    let all = center.delivered().map(|all| all.to_vec());
    for one in all.into_iter().flatten() {
        if id_in(&one).as_ref() == Some(&id) {
            center.remove(&one);
        }
    }
}

fn meaning_of(activation: NSUserNotificationActivationType) -> End {
    match activation {
        NSUserNotificationActivationType::ActionButtonClicked
        | NSUserNotificationActivationType::AdditionalActionClicked => End::Button,
        NSUserNotificationActivationType::ContentsClicked => End::Opened,
        _ => End::Removed,
    }
}

fn tell(message: &NSUserNotification, news: News) {
    let sender = id_in(message).and_then(|id| waiting().get(&id).cloned());
    if let Some(sender) = sender {
        let _ = sender.send(news);
    }
}

fn waiting() -> MutexGuard<'static, BTreeMap<String, Sender<News>>> {
    WAITING.lock().unwrap_or_else(PoisonError::into_inner)
}

fn id_in(message: &NSUserNotification) -> Option<String> {
    message.identifier().map(|id| id.to_string())
}

fn id_of(card: &Card) -> String {
    format!("{} {}", *THIS_START, card.number)
}

fn new_id() -> String {
    NSUUID::new().UUIDString().to_string()
}

#[cfg(test)]
mod tests {
    use objc2::{ClassType, sel};

    use super::*;

    fn card() -> Card {
        Card {
            name: "note:1".into(),
            number: 1,
            title: "phone".into(),
            body: "Buy milk".into(),
        }
    }

    #[test]
    fn the_listener_hears_what_macos_says_about_a_message() {
        for said in [
            sel!(userNotificationCenter:didDeliverNotification:),
            sel!(userNotificationCenter:didActivateNotification:),
            sel!(userNotificationCenter:didDismissAlert:),
        ] {
            assert!(Listener::class().responds_to(said), "{said}");
        }
    }

    #[test]
    fn the_answer_comes_back_to_the_message_that_was_pressed() {
        let one = NSUserNotification::new();
        one.setIdentifier(Some(&NSString::from_str("pressed")));
        let (sender, pressed) = mpsc::channel();
        let (other_sender, other) = mpsc::channel();
        waiting().insert("pressed".into(), sender);
        waiting().insert("another".into(), other_sender);
        tell(&one, News::Arrived);
        tell(&one, News::Ended(End::Opened));
        assert_eq!(wait("pressed", &pressed, &Closing::default()), End::Opened);
        assert!(other.try_recv().is_err());
    }

    #[test]
    fn nobody_waits_for_a_message_that_was_taken_away() {
        let card = card();
        let (sender, news) = mpsc::channel();
        waiting().insert(id_of(&card), sender.clone());
        sender.send(News::Arrived).unwrap();
        remove(&card);
        assert_eq!(
            wait(&id_of(&card), &news, &Closing::default()),
            End::Nothing
        );
    }

    #[test]
    fn a_press_that_comes_late_still_counts() {
        let (sender, news) = mpsc::channel();
        assert_eq!(last_word(&news), End::Removed);
        sender.send(News::Ended(End::Button)).unwrap();
        assert_eq!(last_word(&news), End::Button);
    }

    #[test]
    fn each_kind_of_press_has_its_meaning() {
        type Pressed = NSUserNotificationActivationType;
        assert_eq!(meaning_of(Pressed::ActionButtonClicked), End::Button);
        assert_eq!(meaning_of(Pressed::ContentsClicked), End::Opened);
        assert_eq!(meaning_of(Pressed::None), End::Removed);
    }
}
