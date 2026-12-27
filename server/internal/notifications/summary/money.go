package summary

import "github.com/xicko/tsynapse/server/internal/secrecy"

var (
	moneyWords = secrecy.NewWords(
		" balance", " debited", " credited", " withdraw", " deposit", " transaction", " iban ", " swift ", " account number", " account no", " your account",
		" card ending", " ending in", " ending with", " overdraft", " direct debit", " atm ", " bank", " loan", " mortgage", " credit card", " debit card",
		" үлдэгдэл", " гүйлгээ", " зарлага", " орлого", " данс", " шилжүүл", " карт", " зээл", " банк", " төлбөр",
		" uldegdel", " guilgee", " zarlaga", " orlogo", " dansaar ", " dansnii ", " dansnaas ", " dansand ", " dansnd ", " shiljuul", " zeel", " tulbur",
		" баланс", " списан", " зачислен", " перевод", " остаток", " счет", " счёт", " платеж", " платёж", " кредит",
		" kontostand", " abbuchung", " überweisung", " lastschrift", " konto", " gutschrift",
		" solde ", " virement", " prélèvement", " compte ", " saldo ", " transferencia", " transferência", " cuenta ", " conta ", " bonifico", " addebito",
		" bakiye", " hesab", " przelew", " konta ", "余额", "餘額", "账户", "帳戶", "转账", "轉賬", "银行", "銀行", "残高", "振込", "口座",
		"입금", "출금", "잔액", "계좌", "은행",
	)
	moneyNames = secrecy.NewWords(
		"bank", "banco", "banque", "banca", "банк", "银行", "銀行", "은행", "wallet", "paypal", "alipay", "revolut", "venmo", "cashapp", " cash app ",
		"binance", "coinbase", "crypto", "kraken", "metamask", "monzo", "klarna", "financ", "broker", " invest", " credit", " loan", " pay ", " wise ",
		" n26 ", " zelle ", " tdbm ", " tdb ", "etrade", " trading", "golomt", "голомт", "socialpay", "qpay", "lendmn", "storepay", "monpay", "hipay", "candypay",
	)
)
