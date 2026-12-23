use std::{
    env,
    ops::ControlFlow,
    path::PathBuf,
    sync::{Arc, Mutex, MutexGuard, PoisonError},
    time::Duration,
};

use tauri::async_runtime::{self, JoinHandle};
use tokio::{
    sync::watch,
    time::{Instant, sleep},
};

use super::{
    Launch, Report, Status,
    child::{NodeProcess, Output},
    log::Reader,
};
use crate::mirror;

#[derive(Clone, Copy)]
struct Pace {
    first_delay: Duration,
    longest_delay: Duration,
    stable_after: Duration,
    patience: Duration,
}

const PACE: Pace = Pace {
    first_delay: Duration::from_secs(1),
    longest_delay: Duration::from_secs(60),
    stable_after: Duration::from_secs(60),
    patience: Duration::from_secs(20),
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

pub struct Supervisor {
    order: watch::Sender<Order>,
    keeper: Arc<Keeper>,
    task: Mutex<Task>,
}

impl Supervisor {
    pub fn new(
        binary: PathBuf,
        home: Option<PathBuf>,
        report: impl Fn(Report) + Send + Sync + 'static,
    ) -> Self {
        Self::with_pace(binary, home, PACE, report)
    }

    fn with_pace(
        binary: PathBuf,
        home: Option<PathBuf>,
        pace: Pace,
        report: impl Fn(Report) + Send + Sync + 'static,
    ) -> Self {
        let (order, orders) = watch::channel(Order::Rest);
        let keeper = Arc::new(Keeper {
            binary,
            home,
            pace,
            report: Box::new(report),
        });
        Self {
            order,
            task: Mutex::new(Some(follow(&keeper, orders))),
            keeper,
        }
    }

    pub fn want(&self, launch: Option<Launch>) {
        self.give(launch.map_or(Order::Rest, Order::Run));
    }

    pub async fn end(&self) {
        self.give(Order::End);
        let task = self.task().take();
        if let Some(task) = task {
            let _ = task.await;
        }
    }

    pub fn begin_again(&self) {
        let mut task = self.task();
        let ended = *self.order.borrow() == Order::End;
        if ended {
            self.order.send_replace(Order::Rest);
            *task = Some(follow(&self.keeper, self.order.subscribe()));
        }
    }

    fn task(&self) -> MutexGuard<'_, Task> {
        self.task.lock().unwrap_or_else(PoisonError::into_inner)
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
    home: Option<PathBuf>,
    pace: Pace,
    report: Box<dyn Fn(Report) + Send + Sync>,
}

fn follow(keeper: &Arc<Keeper>, orders: watch::Receiver<Order>) -> JoinHandle<()> {
    let keeper = Arc::clone(keeper);
    async_runtime::spawn(async move { keeper.follow(orders).await })
}

impl Keeper {
    async fn follow(&self, mut orders: watch::Receiver<Order>) {
        loop {
            let order = orders.borrow_and_update().clone();
            match order {
                Order::End => return,
                Order::Run(launch) => {
                    self.keep_running(&launch, &mut orders).await;
                    if orders.has_changed().is_err() {
                        return;
                    }
                }
                Order::Rest => {
                    (self.report)(Report::default());
                    if orders.changed().await.is_err() {
                        return;
                    }
                }
            }
        }
    }

    async fn keep_running(&self, launch: &Launch, orders: &mut watch::Receiver<Order>) {
        let mut backoff = Backoff::new(self.pace);
        loop {
            let started = Instant::now();
            let ControlFlow::Continue(reason) = self.run_once(launch, orders).await else {
                return;
            };
            let delay = backoff.after(started.elapsed());
            log::warn!("the node stopped, next start in {delay:?}: {reason}");
            (self.report)(Report {
                status: Status::Stopped {
                    reason,
                    retry_seconds: delay.as_secs(),
                },
                missing: Vec::new(),
            });
            tokio::select! {
                () = sleep(delay) => {}
                _ = orders.changed() => return,
            }
        }
    }

    async fn run_once(
        &self,
        launch: &Launch,
        orders: &mut watch::Receiver<Order>,
    ) -> ControlFlow<(), String> {
        (self.report)(Report {
            status: Status::Starting,
            missing: Vec::new(),
        });
        let app = mirror::program();
        let environment = launch.environment(env::vars_os(), self.home.as_deref(), app.as_deref());
        let mut process = match NodeProcess::start(&self.binary, environment) {
            Ok(process) => process,
            Err(error) => return ControlFlow::Continue(error.to_string()),
        };
        let mut reader = Reader::default();
        reader.report.status = Status::Starting;
        loop {
            tokio::select! {
                output = process.next() => match output {
                    Output::Line(line) => {
                        if reader.read(&line) {
                            (self.report)(reader.report.clone());
                        }
                    }
                    Output::Ended(status) => {
                        return ControlFlow::Continue(reader.last_words().unwrap_or(status));
                    }
                },
                _ = orders.changed() => {
                    process.stop(self.pace.patience).await;
                    return ControlFlow::Break(());
                }
            }
        }
    }
}

#[cfg(test)]
mod tests;
