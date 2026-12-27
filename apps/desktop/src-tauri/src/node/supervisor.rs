use std::{env, ops::ControlFlow, path::PathBuf, sync::Arc, time::Duration};

use serde_json::json;
use tauri::async_runtime::{self, JoinHandle};
use tokio::{
    sync::{Mutex as Turn, mpsc, oneshot, watch},
    time::{Instant, sleep, timeout},
};

use super::{
    Event, Launch, News, Obstacle, Report, Status,
    child::{Output, Process},
    log::Reader,
};
use crate::{
    mirror,
    words::{self, Language, Reason},
};

const REST: &str = "rest";
const COULD_REST: &str = "couldRest";
const ENDS: &str = "ends";

fn request(about: &str, language: Language) -> String {
    json!({ about: true, "language": language }).to_string()
}

#[derive(Clone, Copy)]
struct Pace {
    first_delay: Duration,
    longest_delay: Duration,
    stable_after: Duration,
    patience: Duration,
    answer: Duration,
}

const PACE: Pace = Pace {
    first_delay: Duration::from_secs(1),
    longest_delay: Duration::from_secs(60),
    stable_after: Duration::from_secs(60),
    patience: Duration::from_secs(20),
    answer: Duration::from_secs(10),
};

struct Backoff {
    pace: Pace,
    next: Duration,
}

impl Backoff {
    fn new(pace: Pace) -> Self {
        Self {
            pace,
            next: pace.first_delay,
        }
    }

    fn after(&mut self, ran: Duration) -> Duration {
        let delay = if ran >= self.pace.stable_after {
            self.pace.first_delay
        } else {
            self.next
        };
        self.next = (delay * 2).min(self.pace.longest_delay);
        delay
    }
}

#[derive(Clone, PartialEq)]
enum Order {
    Rest,
    Run(Launch),
    End,
}

type Task = Option<JoinHandle<()>>;
type Question = oneshot::Sender<Obstacle>;
type QuestionAboutWork = oneshot::Sender<Vec<String>>;

enum Word {
    Rest(Question),
    CouldRest(Question),
    Ends(QuestionAboutWork),
    Line(String),
}

pub struct Supervisor {
    words: mpsc::UnboundedSender<Word>,
    order: watch::Sender<Order>,
    keeper: Arc<Keeper>,
    task: Turn<Task>,
}

impl Supervisor {
    pub fn new(binary: PathBuf, tell: impl Fn(Event) + Send + Sync + 'static) -> Self {
        Self::with_pace(binary, PACE, tell)
    }

    fn with_pace(
        binary: PathBuf,
        pace: Pace,
        tell: impl Fn(Event) + Send + Sync + 'static,
    ) -> Self {
        let (order, orders) = watch::channel(Order::Rest);
        let (words, said) = mpsc::unbounded_channel();
        let keeper = Arc::new(Keeper {
            binary,
            pace,
            tell: Box::new(tell),
            said: Turn::new(said),
        });
        Self {
            words,
            order,
            task: Turn::new(Some(follow(&keeper, orders))),
            keeper,
        }
    }

    pub fn want(&self, launch: Option<Launch>) {
        self.give(launch.map_or(Order::Rest, Order::Run));
    }

    pub async fn rest(&self) -> Obstacle {
        self.ask(Word::Rest).await
    }

    pub async fn could_rest(&self) -> Obstacle {
        self.ask(Word::CouldRest).await
    }

    async fn ask(&self, about: impl FnOnce(Question) -> Word) -> Obstacle {
        let (question, answer) = oneshot::channel();
        let asked = self.words.send(about(question)).is_ok();
        match timeout(self.keeper.pace.answer, answer).await {
            Ok(Ok(obstacle)) if asked => obstacle,
            _ => Some(Reason::NodeSilent.said()),
        }
    }

    pub async fn ends(&self) -> Option<Vec<String>> {
        let (question, answer) = oneshot::channel();
        self.words.send(Word::Ends(question)).ok()?;
        timeout(self.keeper.pace.answer, answer).await.ok()?.ok()
    }

    pub fn say(&self, line: String) {
        if self.words.send(Word::Line(line)).is_err() {
            log::debug!("nobody heard what the app said");
        }
    }

    pub async fn end(&self) {
        let mut task = self.task.lock().await;
        self.give(Order::End);
        if let Some(task) = task.take() {
            let _ = task.await;
        }
    }

    pub async fn begin_again(&self) {
        let mut task = self.task.lock().await;
        let ended = *self.order.borrow() == Order::End;
        if ended {
            self.order.send_replace(Order::Rest);
            *task = Some(follow(&self.keeper, self.order.subscribe()));
        }
    }

    fn give(&self, order: Order) {
        self.order.send_if_modified(|current| {
            let changes = *current != Order::End && *current != order;
            if changes {
                *current = order;
            }
            changes
        });
    }
}

struct Keeper {
    binary: PathBuf,
    pace: Pace,
    tell: Box<dyn Fn(Event) + Send + Sync>,
    said: Turn<mpsc::UnboundedReceiver<Word>>,
}

#[derive(Default)]
struct Asked {
    rest: Option<Question>,
    could_rest: Option<Question>,
    work: Option<QuestionAboutWork>,
}

impl Asked {
    fn answer(&mut self, reader: &mut Reader) -> bool {
        if let Some(obstacle) = reader.could_rest.take()
            && let Some(question) = self.could_rest.take()
        {
            drop(question.send(obstacle));
        }
        if let Some(work) = reader.ends.take()
            && let Some(question) = self.work.take()
        {
            drop(question.send(work));
        }
        let Some(obstacle) = reader.rest.take() else {
            return false;
        };
        let rests = obstacle.is_none();
        let question = self.rest.take();
        let is_heard = question.is_some_and(|question| question.send(obstacle).is_ok());
        rests && !is_heard
    }
}

struct Wishes<'a> {
    orders: watch::Receiver<Order>,
    words: &'a mut mpsc::UnboundedReceiver<Word>,
}

impl Wishes<'_> {
    async fn changed_while_nothing_runs(&mut self) -> Result<(), watch::error::RecvError> {
        loop {
            tokio::select! {
                changed = self.orders.changed() => return changed,
                Some(word) = self.words.recv() => match word {
                    Word::Rest(question) | Word::CouldRest(question) => drop(question.send(None)),
                    Word::Ends(question) => drop(question.send(Vec::new())),
                    Word::Line(_) => {}
                },
            }
        }
    }
}

fn follow(keeper: &Arc<Keeper>, orders: watch::Receiver<Order>) -> JoinHandle<()> {
    let keeper = Arc::clone(keeper);
    async_runtime::spawn(async move { keeper.follow(orders).await })
}

impl Keeper {
    fn report(&self, status: Status) {
        (self.tell)(Event::Report(Report {
            status,
            missing: Vec::new(),
        }));
    }

    async fn follow(&self, orders: watch::Receiver<Order>) {
        let mut said = self.said.lock().await;
        let mut wishes = Wishes {
            orders,
            words: &mut said,
        };
        loop {
            let order = wishes.orders.borrow_and_update().clone();
            match order {
                Order::End => return,
                Order::Run(launch) => {
                    self.keep_running(launch, &mut wishes).await;
                    if wishes.orders.has_changed().is_err() {
                        return;
                    }
                }
                Order::Rest => {
                    self.report(Status::Off);
                    if wishes.changed_while_nothing_runs().await.is_err() {
                        return;
                    }
                }
            }
        }
    }

    async fn keep_running(&self, mut launch: Launch, wishes: &mut Wishes<'_>) {
        let mut backoff = Backoff::new(self.pace);
        loop {
            let started = Instant::now();
            let ControlFlow::Continue(reason) = self.run_once(&mut launch, wishes).await else {
                return;
            };
            let delay = backoff.after(started.elapsed());
            let program = launch.command();
            log::warn!("{program} stopped, next start in {delay:?}: {reason}");
            self.report(Status::Stopped {
                reason,
                retry_seconds: delay.as_secs(),
            });
            tokio::select! {
                () = sleep(delay) => {}
                _ = wishes.changed_while_nothing_runs() => return,
            }
        }
    }

    async fn run_once(
        &self,
        launch: &mut Launch,
        wishes: &mut Wishes<'_>,
    ) -> ControlFlow<(), String> {
        self.report(Status::Starting);
        let app = mirror::program();
        let environment = launch.environment(env::vars_os(), app.as_deref());
        let mut process = match Process::start(&self.binary, launch.command(), environment) {
            Ok(process) => process,
            Err(error) => return ControlFlow::Continue(error.to_string()),
        };
        let mut reader = Reader::new(launch.command());
        let mut asked = Asked::default();
        loop {
            tokio::select! {
                output = process.next() => match output {
                    Output::Log(line) => {
                        if reader.read(&line) {
                            (self.tell)(Event::Report(reader.report.clone()));
                        }
                        let rests_for_nobody = asked.answer(&mut reader);
                        if rests_for_nobody {
                            log::warn!("{} rests for nobody and starts again", launch.command());
                            process.stop(self.pace.patience).await;
                            return ControlFlow::Break(());
                        }
                    }
                    Output::News(line) => match serde_json::from_str::<News>(&line) {
                        Ok(news) => (self.tell)(Event::News(news)),
                        Err(_) => log::warn!("{} sent something unreadable", launch.command()),
                    },
                    Output::Ended(status) => {
                        return ControlFlow::Continue(reader.last_words().unwrap_or(status));
                    }
                },
                Some(word) = wishes.words.recv() => match word {
                    Word::Rest(question) => {
                        let is_told = process.tell(&request(REST, words::spoken())).await;
                        asked.rest = is_told.then_some(question);
                    }
                    Word::CouldRest(question) => {
                        let is_told = process.tell(&request(COULD_REST, words::spoken())).await;
                        asked.could_rest = is_told.then_some(question);
                    }
                    Word::Ends(question) => {
                        let is_told = process.tell(&request(ENDS, words::spoken())).await;
                        asked.work = is_told.then_some(question);
                    }
                    Word::Line(line) => {
                        if !process.tell(&line).await {
                            log::warn!("{} did not hear the app", launch.command());
                        }
                    }
                },
                changed = wishes.orders.changed() => {
                    let order = changed.ok().map(|()| wishes.orders.borrow_and_update().clone());
                    if let Some(Order::Run(next)) = order
                        && let Some(change) = launch.change_to(&next, app.as_deref())
                        && process.tell(&change).await
                    {
                        *launch = next;
                        continue;
                    }
                    process.stop(self.pace.patience).await;
                    return ControlFlow::Break(());
                }
            }
        }
    }
}

#[cfg(test)]
mod tests;
