use std::{
    future::Future,
    sync::{
        Arc,
        atomic::{AtomicBool, Ordering},
    },
    time::Duration,
};

use tauri::async_runtime;
use tokio::{sync::mpsc, time::sleep};

#[derive(Clone, Copy)]
struct Pace {
    first_look: Duration,
    next_look: Duration,
}

const NEXT_LOOK: Duration = Duration::from_secs(60);

enum Wish {
    Show,
    Hide,
}

pub trait Stage: Send + Sync + 'static {
    fn show(&self) -> impl Future<Output = ()> + Send;
    fn hide(&self) -> impl Future<Output = bool> + Send;
    fn would_lose_something(&self) -> impl Future<Output = bool> + Send;
    fn close(&self) -> impl Future<Output = ()> + Send;
}

pub struct Page {
    wishes: mpsc::UnboundedSender<Wish>,
    is_resting: Arc<AtomicBool>,
}

impl Page {
    pub fn new(stage: impl Stage, rest: Duration) -> Self {
        let pace = Pace {
            first_look: rest,
            next_look: NEXT_LOOK,
        };
        Self::with_pace(stage, pace)
    }

    fn with_pace(stage: impl Stage, pace: Pace) -> Self {
        let (wishes, wished) = mpsc::unbounded_channel();
        let is_resting = Arc::new(AtomicBool::new(false));
        async_runtime::spawn(keep(stage, wished, Arc::clone(&is_resting), pace));
        Self { wishes, is_resting }
    }

    pub fn show(&self) {
        self.wish(Wish::Show);
    }

    pub fn hide(&self) {
        self.wish(Wish::Hide);
    }

    pub fn is_resting(&self) -> bool {
        self.is_resting.load(Ordering::SeqCst)
    }

    fn wish(&self, wish: Wish) {
        if self.wishes.send(wish).is_err() {
            log::error!("nothing looks after the window any more");
        }
    }
}

async fn keep(
    stage: impl Stage,
    mut wishes: mpsc::UnboundedReceiver<Wish>,
    is_resting: Arc<AtomicBool>,
    pace: Pace,
) {
    let mut is_hidden = false;
    loop {
        tokio::select! {
            biased;
            wish = wishes.recv() => match wish {
                Some(Wish::Show) => {
                    stage.show().await;
                    is_resting.store(false, Ordering::SeqCst);
                    is_hidden = false;
                }
                Some(Wish::Hide) => is_hidden = stage.hide().await,
                None => return,
            },
            () = until_nobody_needs_it(&stage, pace), if is_hidden => {
                is_resting.store(true, Ordering::SeqCst);
                stage.close().await;
                is_hidden = false;
            }
        }
    }
}

async fn until_nobody_needs_it(stage: &impl Stage, pace: Pace) {
    sleep(pace.first_look).await;
    while stage.would_lose_something().await {
        sleep(pace.next_look).await;
    }
}

#[cfg(test)]
mod tests {
    use std::{
        sync::{
            atomic::Ordering::SeqCst,
            mpsc::{Receiver, RecvTimeoutError, Sender, channel},
        },
        time::Instant,
    };

    use super::*;

    const QUICK: Pace = Pace {
        first_look: Duration::from_millis(100),
        next_look: Duration::from_millis(20),
    };
    const SOON: Duration = Duration::from_secs(10);
    const A_WHILE: Duration = Duration::from_millis(400);

    #[derive(Default)]
    struct Screen {
        is_needed: AtomicBool,
        never_answers: AtomicBool,
        fills_the_screen: AtomicBool,
    }

    struct Actor {
        screen: Arc<Screen>,
        steps: Sender<&'static str>,
    }

    impl Actor {
        fn step(&self, step: &'static str) {
            let _ = self.steps.send(step);
        }
    }

    impl Stage for Actor {
        async fn show(&self) {
            self.step("show");
        }

        async fn hide(&self) -> bool {
            self.step("hide");
            !self.screen.fills_the_screen.load(SeqCst)
        }

        async fn would_lose_something(&self) -> bool {
            self.step("ask");
            if self.screen.never_answers.load(SeqCst) {
                std::future::pending::<()>().await;
            }
            self.screen.is_needed.load(SeqCst)
        }

        async fn close(&self) {
            self.step("close");
        }
    }

    fn open(pace: Pace) -> (Page, Arc<Screen>, Receiver<&'static str>) {
        let screen = Arc::new(Screen::default());
        let (sender, steps) = channel();
        let actor = Actor {
            screen: Arc::clone(&screen),
            steps: sender,
        };
        (Page::with_pace(actor, pace), screen, steps)
    }

    fn next(steps: &Receiver<&'static str>) -> &'static str {
        steps.recv_timeout(SOON).unwrap()
    }

    fn nothing_more(steps: &Receiver<&'static str>) {
        assert_eq!(steps.recv_timeout(A_WHILE), Err(RecvTimeoutError::Timeout));
    }

    #[test]
    fn a_hidden_page_is_closed_after_a_while_and_only_once() {
        let (page, _, steps) = open(QUICK);
        let hidden_at = Instant::now();
        page.hide();
        assert_eq!(
            [next(&steps), next(&steps), next(&steps)],
            ["hide", "ask", "close"]
        );
        assert!(hidden_at.elapsed() >= QUICK.first_look);
        nothing_more(&steps);
        assert!(page.is_resting(), "closing it must not end the app");
        page.show();
        assert_eq!(next(&steps), "show");
        nothing_more(&steps);
        assert!(!page.is_resting());
    }

    #[test]
    fn a_page_in_view_stays() {
        let (page, screen, steps) = open(QUICK);
        nothing_more(&steps);
        page.hide();
        page.show();
        assert_eq!([next(&steps), next(&steps)], ["hide", "show"]);
        nothing_more(&steps);
        screen.fills_the_screen.store(true, SeqCst);
        page.hide();
        assert_eq!(next(&steps), "hide");
        nothing_more(&steps);
    }

    #[test]
    fn a_page_that_would_lose_something_is_asked_again() {
        let (page, screen, steps) = open(QUICK);
        screen.is_needed.store(true, SeqCst);
        page.hide();
        assert_eq!(next(&steps), "hide");
        for _ in 0..5 {
            assert_eq!(next(&steps), "ask");
        }
        screen.is_needed.store(false, SeqCst);
        assert!(steps.iter().any(|step| step == "close"));
        nothing_more(&steps);
    }

    #[test]
    fn the_window_does_not_wait_for_a_page_that_never_answers() {
        let (page, screen, steps) = open(QUICK);
        screen.never_answers.store(true, SeqCst);
        page.hide();
        assert_eq!([next(&steps), next(&steps)], ["hide", "ask"]);
        page.show();
        assert_eq!(next(&steps), "show");
        nothing_more(&steps);
    }
}
