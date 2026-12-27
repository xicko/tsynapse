package summary

import "testing"

func chat(title, body string) Text {
	category := "COMMUNICATION"
	return Text{App: App{Platform: "android", ID: "com.example.chat", Name: "Chat", Category: &category}, Title: title, Body: body}
}

func TestATextWithACodeIsNeverSentWhereverTheCodeStands(t *testing.T) {
	for _, text := range []Text{
		chat("Sample", "Таны баталгаажуулах код: 482913"),
		chat("482913 is your code", ""),
		chat("Sign in", "4 8 2 9"),
		{App: App{Name: "Password keeper"}, Title: "Ann", Body: "Hello"},
	} {
		if !text.IsPrivate() {
			t.Errorf("sent %q from %q in %q", text.Body, text.Title, text.App.Name)
		}
	}
}

func TestNewsOfMoneyIsNeverSent(t *testing.T) {
	for _, text := range []Text{
		chat("Sample", "Your balance is 1 250 USD"),
		chat("Sample", "5 USD was debited from your account"),
		chat("Sample", "Таны данснаас 50000 төгрөг зарлага гарлаа"),
		chat("Sample", "ORLOGO: 50,000 ULDEGDEL: 100"),
		chat("Sample", "Списание 500 р. Баланс 20"),
		chat("Sample", "Kontostand 12,40 EUR"),
		chat("Sample", "您的账户转账 500 元"),
		chat("Sample Bank", "Hello"),
		chat("Голомт банк", "Сайн байна уу"),
		chat("132525", "Hello"),
		chat("1900", "Hello"),
	} {
		if !text.IsPrivate() {
			t.Errorf("sent %q from %q", text.Body, text.Title)
		}
	}
}

func TestOrdinaryTextsAreSent(t *testing.T) {
	for _, body := range []string{
		"See you at six",
		"Dinner at 18:30?",
		"The meeting moved to 14:00, room 12",
		"Маргааш 10 цагт уулзъя",
		"Маргааш цаг агаар дулаарна",
		"Can you review this today?",
		"Lunch was 20 dollars",
		"Est-ce que tu viens dans 10 minutes ?",
		"Ich komme um 7",
		"내일 만나요",
	} {
		if chat("Ann", body).IsPrivate() {
			t.Errorf("left out %q", body)
		}
	}
}

func TestWhichAppsAreLeftOutByThemselves(t *testing.T) {
	named := func(name string) *string { return &name }
	for _, check := range []struct {
		app  App
		want Reason
	}{
		{App{Platform: "android", ID: "com.example.chat", Name: "Chat", Category: named("COMMUNICATION"), Publisher: named("Sample Studio")}, Allowed},
		{App{Platform: "android", ID: "com.example.chat", Name: "Chat", Category: named("COMMUNICATION"), Publisher: named("")}, Allowed},
		{App{Platform: "android", ID: "com.example.chat", Name: "Chat", Category: named("COMMUNICATION")}, Unchecked},
		{App{Platform: "android", ID: "com.example.sample", Name: "Sample", Category: named("BUSINESS"), Publisher: named("Sample and Example Bank")}, Money},
		{App{Platform: "android", ID: "com.example.sample", Name: "Sample", Category: named("FINANCE")}, Money},
		{App{Platform: "android", ID: "com.samplebank.retail", Name: "Sample", Category: named("BUSINESS")}, Money},
		{App{Platform: "android", ID: "com.example.sample", Name: "Төрийн Банк", Category: named("")}, Money},
		{App{Platform: "android", ID: "com.example.pay", Name: "Sample", Category: named("TOOLS")}, Money},
		{App{Platform: "android", ID: "com.example.sample", Name: "Sample", Category: named(""), Publisher: named("")}, Unlisted},
		{App{Platform: "android", ID: "com.example.sample", Name: "Sample"}, Unchecked},
		{App{Platform: "macos", ID: "com.example.mail", Name: "Mail"}, Allowed},
		{App{Platform: "windows", ID: "Sample.Banking", Name: "Sample"}, Money},
	} {
		if got := check.app.LeftOutFor(); got != check.want {
			t.Errorf("%+v is left out for %q, want %q", check.app, got, check.want)
		}
	}
}
