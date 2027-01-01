#[cfg(not(target_os = "linux"))]
use super::LookedAt;
#[cfg(target_os = "macos")]
use super::Menu;
use super::{Asks, Choice, Download, Leaving, Note, Reason, Rights, Tray, Update, Words};
use crate::{address::AddressError, error::Error};

pub const MONGOLIAN: Words = Words {
    #[cfg(target_os = "macos")]
    menu: Menu {
        about: "Аппын тухай",
        services: "Үйлчилгээ",
        hide: "tsynapse-г нуух",
        hide_others: "Бусдыг нуух",
        show_all: "Бүгдийг харуулах",
        file: "Файл",
        close: "Хаах",
        edit: "Засах",
        undo: "Буцаах",
        redo: "Дахин хийх",
        cut: "Таслах",
        copy: "Хуулах",
        paste: "Буулгах",
        select_all: "Бүгдийг сонгох",
        view: "Харагдац",
        reload: "Дахин ачаалах",
        full_screen: "Бүтэн дэлгэц",
        go: "Очих",
        window: "Цонх",
        minimize: "Цонхыг багасгах",
        zoom: "Цонхыг томруулах",
        all_to_front: "Бүгдийг урагш гаргах",
        help: "Тусламж",
    },
    quit: "Гарах",
    tray: Tray {
        open: "tsynapse-г нээх",
        panel: "Самбарыг нээх",
        copied: "Хуулсан текстүүд",
        requests: |waiting| match waiting {
            0 => "Таныг хүлээж буй агент алга".into(),
            _ => format!("Агентын {waiting} хүсэлт таныг хүлээж байна"),
        },
    },
    copy: "Хуулах",
    cancel: "Цуцлах",
    allow: "Зөвшөөрөх",
    keep_off: "Унтраалттай үлдээх",
    wake: Asks {
        title: "Энэ компьютерээр дамжуулан бусад төхөөрөмжийг асаах уу?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр энэ компьютерийн сүлжээн дэх \
                 төхөөрөмжүүдийг өөрийн аль ч төхөөрөмжөөс асааж чадна."
            )
        },
    },
    adb: Asks {
        title: "Энэ компьютерээр дамжуулан утас удирдах уу?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр энэ компьютертэй холбосон утас бүрийг \
                 удирдаж чадна: дэлгэцийг нь харах, дарах, command ажиллуулах, апп суулгах. Үүний \
                 өмнө хаб энэ компьютерт итгэсэн байх ёстой."
            )
        },
    },
    power: Asks {
        title: "Төхөөрөмжүүд тань энэ компьютерийг унтрааж болох уу?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр аль ч төхөөрөмжөөсөө энэ компьютерийг \
                 sleep-хийх, унтраах, унтрааж асаах, түгжих боломжтой болно. Таныг энд ажиллаж \
                 байх үед ч мөн адил."
            )
        },
    },
    terminal: Asks {
        title: "Энэ компьютер дээр терминал нээхийг зөвшөөрөх үү?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр аль ч төхөөрөмжөөсөө энэ компьютер \
                 дээр терминал нээж, таны нэрийн өмнөөс ямар ч command ажиллуулж чадна. Энд хэн ч \
                 суугаагүй үед ч мөн адил."
            )
        },
    },
    agents: Asks {
        title: "Энэ компьютер дээр агент ажиллуулахыг зөвшөөрөх үү?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр энэ компьютер дээр AI агент \
                 эхлүүлж чадна. Агент таны сонгосон фолдерт таны нэрийн өмнөөс ажиллана: файлыг \
                 нь уншиж, өөрчилж, command ажиллуулж чадна."
            )
        },
    },
    folders: Asks {
        title: "Энэ компьютерийн фолдерыг синк хийх үү?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр таны хэрэглэгчийн фолдер дотроос \
                 фолдер сонгож чадна. Файлууд нь тэр фолдертой бусад компьютер руу очно. Тэнд \
                 өөрчилсөн, устгасан зүйл энд ч мөн өөрчлөгдөж, устана."
            )
        },
    },
    explorer: Asks {
        title: "Энэ компьютерийн бүх файлыг харуулах уу?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр энэ компьютер дээрх таны бүх файлыг \
                 өөрийн аль ч төхөөрөмжөөс нээж, өөрчилж, устгаж чадна. Энд хэн ч байхгүй үед ч \
                 мөн адил."
            )
        },
    },
    mirror: Asks {
        title: "Энэ компьютерийн мэдэгдлийг илгээх үү?",
        text: |hub| {
            format!(
                "{hub} хаягтай хабыг ашиглах эрхтэй хүн бүр энэ компьютерийн мэдэгдлийг аль ч \
                 төхөөрөмж дээрээ бүтэн эхээр нь уншиж чадна. Үүнд хувийн мессеж, нэг удаагийн \
                 код ч орно."
            )
        },
    },
    paste: Asks {
        title: "Самбараас бусад програмд шууд буулгах уу?",
        text: |hub| {
            format!(
                "Самбараас сонгосон зүйл тань идэвхтэй програм руу шууд орно, нээлттэй терминал \
                 руу ч мөн адил. Жагсаалтад {hub} хаягтай хабын бүх төхөөрөмжийн текст байна."
            )
        },
    },
    camera: Asks {
        title: "Энэ компьютерийн камерыг харуулах уу?",
        text: |hub| {
            format!(
                "Та бусад төхөөрөмжөөсөө {hub} хаягтай хабаар дамжуулан энэ компьютерийн камерыг \
                 шууд харж чадна. Хабын бусад хэрэглэгч харж чадахгүй. Камерыг харах бүрд хэн \
                 харж байгааг энэ компьютер дээр мессежээр хэлнэ."
            )
        },
    },
    #[cfg(not(target_os = "linux"))]
    looked_at: LookedAt {
        title: "Камер ажиллаж байна",
        looks: |login, device| match device {
            Some(device) => {
                format!("{login} энэ компьютерийн камерыг харж байна. Төхөөрөмж: {device}.")
            }
            None => format!("{login} энэ компьютерийн камерыг харж байна."),
        },
        stop: "Зогсоох",
    },
    folder_for_agents: "Агент ажиллаж болох фолдерыг сонгоно уу",
    folder_for_files: "Төхөөрөмжүүдээс тань ирэх файлын фолдерыг сонгоно уу",
    leaving: Leaving {
        quit: Choice {
            title: "Аппаас гарах уу?",
            no: "Нээлттэй үлдээх",
            yes: "Гарах",
        },
        update: Choice {
            title: "tsynapse-г одоо шинэчлэх үү?",
            no: "Одоо биш",
            yes: "Одоо шинэчлэх",
        },
        reload: Choice {
            title: "Хуудсыг дахин ачаалах уу?",
            no: "Үлдээх",
            yes: "Дахин ачаалах",
        },
        reload_loses: "Бичсэн зүйл алга болж, байршуулж буй файл зогсоно.",
        starts_again: "Апп дахин эхэлнэ.",
        ends: "Энэ компьютер дээр дараах ажил зогсоно:",
        sends: |files| match files {
            1 => "файл илгээж байна".into(),
            _ => format!("{files} файл илгээж байна"),
        },
        downloads: "файл татаж байна",
        fetches: "файл таталт, аппыг дахин нээхэд үргэлжилнэ",
        pages: "апп дээр бичсэн зүйл эсвэл байршуулж буй файл",
        unchecked: "Энэ компьютер дээр юу ажиллаж байгааг шалгаж чадсангүй. Агент, терминал, \
                    дамжуулалт зогсоно.",
    },
    update: Update {
        title: "tsynapse-г шинэчлэх үү?",
        now: "Одоо шинэчлэх",
        later: "Дараа",
        ready: |release| {
            format!("{release} хувилбар бэлэн боллоо. Хариулахгүй бол цонх хаалттай үед суулгана.")
        },
        on_hub: |release| format!("{release} хувилбар таны хаб дээр байна."),
    },
    starts_by_itself: Note {
        title: "tsynapse одоо компьютертэй хамт эхэлнэ",
        body: "Таныг нэвтрэхэд апп цонх нээлгүй холбогдоно. Үүнийг тохиргооноос унтрааж болно.",
    },
    shares_texts: Note {
        title: "Бүх төхөөрөмжид тань нэг clipboard",
        body: "Энэ компьютер дээр хуулсан зүйл одооноос бусад төхөөрөмж рүү тань очно, тэнд \
               хуулсан нь энд ирнэ. Нууц үг шиг харагдах зүйл энд үлдэнэ. Үүнийг энэ аппын \
               тохиргооноос унтрааж болно.",
    },
    shares_pictures: Note {
        title: "Зураг өөрөө хамт очно",
        body: "Энэ компьютер дээр хуулсан дэлгэцийн зураг, бусад зураг одооноос бусад төхөөрөмж \
               рүү тань мөн очно. Зурган дотор нууц үг байгаа эсэхийг шалгадаггүй. Үүнийг \
               \"Хуулсан\" хуудаснаас унтрааж болно.",
    },
    #[cfg(windows)]
    proves_the_mirror: Note {
        title: "Энэ компьютерийн мэдэгдэл",
        body: "tsynapse мэдэгдэл уншиж чадаж байгаа эсэхийг үүгээр шалгаж байна.",
    },
    another_hub: "Энэ компьютерийн хаб солигдлоо",
    no_longer_offers: |names| {
        format!(
            "Энэ аппын тохиргоонд дахин зөвшөөрөх хүртэл дараах зүйл унтраалттай байна: {}.",
            names.join(", ")
        )
    },
    rights: Rights {
        receiving: "файл хүлээж авах",
        terminal: "shell",
        agents: "агент",
        folders: "фолдер синк хийх",
        explorer: "бүх файлаа харуулах",
        mirror: "мэдэгдэл илгээх",
        camera: "камер харуулах",
        paste: "самбараас буулгах",
        wake: "бусад төхөөрөмжийг асаах",
        adb: "утас удирдах",
        sleep: "компьютерийг sleep-хийх",
        shutdown: "компьютерийг унтраах",
    },
    download: Download {
        finished: "Татаж дууслаа",
        is_there: |name| format!("{name} татсан файлын фолдерт байна"),
        failed: "Татаж чадсангүй",
        is_missing: |name| format!("{name} хадгалагдсангүй"),
        unnamed: "Файл",
    },
    files: "Файл",
    reason,
    problem,
};

fn reason(reason: Reason) -> &'static str {
    match reason {
        Reason::ClipboardOnWayland => {
            "Энэ компьютер Wayland ашигладаг тул энд хуулсан зүйл бусад төхөөрөмж рүү өөрөө \
             очихгүй. \"Хуулсан\" хуудаснаас, эсвэл терминалд tsyn copy гэж бичиж илгээнэ үү."
        }
        Reason::NoClipboard => "Энэ компьютер дээр апп ашиглаж болох clipboard алга.",
        #[cfg(target_os = "macos")]
        Reason::MacKeepsTheClipboard => {
            "macOS clipboard-ыг уншихыг tsynapse-д зөвшөөрөхгүй байна. System Settings, Privacy & \
             Security, Paste from Other Apps дотор зөвшөөрнө үү."
        }
        #[cfg(target_os = "macos")]
        Reason::MacKeepsTheCamera => {
            "macOS камер ашиглахыг tsynapse-д зөвшөөрөхгүй байна. System Settings, Privacy & \
             Security, Camera дотор зөвшөөрнө үү."
        }
        #[cfg(windows)]
        Reason::WindowsKeepsTheCamera => {
            "Windows камер ашиглахыг tsynapse-д зөвшөөрөхгүй байна. Windows-ийн нууцлалын \
             тохиргооны Camera дотор зөвшөөрнө үү. Desktop apps гэснийг ч асаана."
        }
        Reason::KeysOnWayland => {
            "Энэ компьютер Wayland ашигладаг. Тэнд апп товчны хослолыг хүлээж авч чаддаггүй."
        }
        Reason::KeysTaken => {
            "Өөр програм эдгээр товчийг ашиглаж байна. Тохиргооноос өөр товч сонгоно уу."
        }
        Reason::WindowOpen => "цонх нээлттэй байна",
        Reason::PageUnfinished => "хуудсан дээр дуусаагүй зүйл байна",
        Reason::AskedToUpdate => "шинэчлэх эсэхийг танаас асуусан",
        Reason::WorkRuns => "энэ компьютер дээр ажил үргэлжилж байна",
        Reason::NodeSilent => "tsynapse програм хариулахгүй байна",
        #[cfg(target_os = "macos")]
        Reason::DidNotOpen => "macOS нээж чадаагүй тул өмнөх хувилбарыг буцаалаа",
        #[cfg(target_os = "macos")]
        Reason::DidNotStart => "эхлээгүй тул өмнөх хувилбарыг буцаалаа",
        #[cfg(target_os = "macos")]
        Reason::Stopped => "хабтай холбогдохоосоо өмнө зогссон тул өмнөх хувилбарыг буцаалаа",
        #[cfg(not(windows))]
        Reason::MacHidesNotifications => {
            "macOS аль ч аппад бусад аппын мэдэгдлийг уншихыг зөвшөөрдөггүй"
        }
        #[cfg(windows)]
        Reason::WindowsRefuses => {
            "Windows мэдэгдэл уншихыг энэ аппад зөвшөөрөхгүй байна. Windows-ийн нууцлалын \
             тохиргооны Notifications дотор зөвшөөрнө үү"
        }
        #[cfg(windows)]
        Reason::WindowsShowsNone => {
            "Windows мэдэгдэл уншихыг энэ аппад зөвшөөрсөн ч нэгийг ч харуулахгүй байна. Зарим \
             компьютер мэдэгдлийг зөвхөн гарын үсэгтэй багцаас суулгасан аппад харуулдаг"
        }
    }
}

fn problem(error: &Error) -> String {
    match error {
        Error::Address(error) => address(error).into(),
        Error::Settings(cause) => format!("тохиргоог хадгалж чадсангүй: {cause}"),
        Error::OwnProgram(cause) => format!("апп өөрийн програмыг олж чадсангүй: {cause}"),
        Error::StartAtLogin(cause) => {
            format!("нэвтрэх үед эхлэх тохиргоог өөрчилж чадсангүй: {cause}")
        }
        Error::Notification(cause) => format!("мэдэгдлийг харуулж чадсангүй: {cause}"),
        Error::Message(cause) => format!("мессежийг харуулж чадсангүй: {cause}"),
        #[cfg(windows)]
        Error::Toast(cause) => format!("Windows мессежийг хүлээж авсангүй: {cause}"),
        Error::Update(cause) => format!("шинэчилж чадсангүй: {cause}"),
        Error::NotLinked => "эхлээд энэ компьютерийг хабтай холбоно уу".into(),
        Error::NoNews => {
            "эхлээд \"Мэдэгдэл харуулах\" тохиргоог асаана уу, тэгвэл апп хабтай холбогдоно".into()
        }
        Error::AlreadyAsked => "нээлттэй байгаа асуултад эхлээд хариулна уу".into(),
        Error::JustRefused(seconds) => {
            format!("сая татгалзсан тул {seconds} секундын турш дахин асуухгүй")
        }
        Error::AnotherHub => "асууж байх хооронд хаб солигдсон тул юу ч асаасангүй".into(),
        Error::NoAgentFolder => "эхлээд агентын фолдерыг сонгоно уу".into(),
        Error::FolderName => {
            "фолдерын нэрэнд tsynapse програмын уншиж чадахгүй тэмдэгт байна".into()
        }
        Error::NoReceiveFolder => "ирсэн файлын фолдер алга".into(),
        Error::Open(cause) => format!("фолдерыг нээж чадсангүй: {cause}"),
        Error::FileToSend(cause) => format!("файлыг уншиж чадсангүй: {cause}"),
        Error::FileChanged => "файлыг уншиж чадсангүй: сонгосны дараа өөрчлөгдсөн байна".into(),
        Error::NotCopied(cause) => format!("файлыг хуулж чадсангүй: {cause}"),
        Error::NotDelivered(cause) => format!("файл энэ замаар хүрсэнгүй: {cause}"),
        Error::DeliveryInterrupted => "файл хүрсэнгүй: илгээж байхад тасалдсан".into(),
        Error::Mirror(cause) => reason(*cause).into(),
        Error::Clipboard(cause) => format!("clipboard-д хуулж чадсангүй: {cause}"),
        Error::Keys(cause) => format!("эдгээр товчоор самбарыг нээх боломжгүй: {cause}"),
        Error::PlainKey => "Ctrl, Alt эсвэл Cmd товчийг өөр товчтой хамт дарна уу".into(),
        Error::KeysOfTheOtherPart => "эдгээр товч самбарын нөгөө хэсгийг нээдэг".into(),
        Error::OutsideTailnet => "энэ хаяг tailnet дотор алга".into(),
        Error::NoSession => "энэ бол агентын session биш".into(),
        Error::NoScreenProgram => "энэ компьютерийн дэлгэцийг нээх програм энд алга".into(),
        #[cfg(windows)]
        Error::RemoteDesktop(cause) => format!("Remote Desktop эхэлсэнгүй: {cause}"),
        Error::Menu(cause) => format!("цэсийн жагсаалтыг уншиж чадсангүй: {cause}"),
        Error::Search(cause) => format!("хаб хайж чадсангүй: {cause}"),
        Error::SearchTooLong => "хаб хайхад хэт удсан".into(),
        Error::NoUpdates => "энэ хувилбар өөрийгөө шинэчилж чадахгүй".into(),
        Error::HubOutside => {
            "хаб tailnet дотор биш, https хаяг ч алга тул түүнээс шинэчлэлт авахгүй".into()
        }
        #[cfg(target_os = "macos")]
        Error::NotInstalled => "энэ апп суулгах файл эсвэл түр фолдероос ажиллаж байна. Эхлээд \
                                Applications фолдерт хийнэ үү"
            .into(),
        Error::HubSilent => "хаб хариулсангүй".into(),
        Error::Untrusted => "хабаас ирсэн файлд энэ аппын гарын үсэг алга".into(),
        Error::TooLarge => "хабаас ирсэн файл хэт том байна".into(),
        Error::App(cause) => cause.to_string(),
    }
}

fn address(error: &AddressError) -> &'static str {
    match error {
        AddressError::NotAnAddress => "энэ нь хаяг биш байна",
        AddressError::Scheme => "хаяг http:// эсвэл https:// гэж эхлэх ёстой",
        AddressError::Credentials => "хаягт хэрэглэгчийн нэр, нууц үг байж болохгүй",
        AddressError::Path => "хаягт зам байж болохгүй",
    }
}
