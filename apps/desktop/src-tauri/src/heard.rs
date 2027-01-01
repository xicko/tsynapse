use objc2::{
    extern_class, extern_methods,
    runtime::{NSObject, Sel},
};
use objc2_foundation::{NSNotificationCenter, NSString};

extern_class!(
    #[unsafe(super(NSObject))]
    #[name = "NSNotificationCenter"]
    struct Center;
);

impl Center {
    extern_methods!(
        #[unsafe(method(addObserver:selector:name:object:))]
        fn tell(&self, watcher: &NSObject, how: Sel, what: &NSString, whose: Option<&NSObject>);
    );
}

pub fn hear(watcher: &NSObject, how: Sel, names: &[&str]) {
    match NSNotificationCenter::defaultCenter().downcast::<Center>() {
        Ok(center) => {
            for name in names {
                center.tell(watcher, how, &NSString::from_str(name), None);
            }
        }
        Err(_) => log::error!("nothing is heard about {names:?}"),
    }
}
